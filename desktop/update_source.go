// The desktop app checks for updates without GitHub's REST API, whose
// unauthenticated limit is 60 requests an hour: releases.atom lists the
// desktop releases in feed order, and the signed manifest of the newest
// one names the archive. Failures are reported in Chinese with a stable
// code, followed by the original error for diagnosis.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/netproxy"
)

const (
	// githubRepo is the only repository the app updates from.
	githubRepo = "zhangyingwei/weeco"
	// defaultAtomURL lists the repository's releases newest first.
	defaultAtomURL = "https://github.com/" + githubRepo + "/releases.atom"
	// defaultDownloadBase is where a release keeps the manifest and archives.
	defaultDownloadBase = "https://github.com/" + githubRepo + "/releases/download/"
	// tagPrefix marks the desktop releases; CLI releases share the feed.
	tagPrefix = "desktop-v"
	// tagURLPrefix is the release page an Atom entry links to.
	tagURLPrefix = "https://github.com/" + githubRepo + "/releases/tag/"

	userAgent = "Weeco-Updater"

	// requestTimeout bounds the Atom feed and the manifest; the archive
	// download has no client timeout but a generous context deadline.
	requestTimeout  = 20 * time.Second
	downloadTimeout = 15 * time.Minute

	// maxManifestBytes is what MyGo accepts and validates for a manifest.
	maxManifestBytes = 1 << 20
	// maxAtomBytes bounds the feed, which is far smaller in practice.
	maxAtomBytes = 1 << 20
	// maxRawErrorRunes caps the original error appended to a message.
	maxRawErrorRunes = 300
	// maxRedirects is how many HTTPS hops a request may follow.
	maxRedirects = 10
	// updateAttempts bounds the atom/manifest GET retries: one retry covers a
	// transient 5xx, connection reset or timeout. Archive downloads are never
	// retried.
	updateAttempts = 2
	// updateRetryBackoff is the pause before the retry.
	updateRetryBackoff = 200 * time.Millisecond
)

// Error codes and their Chinese explanations. The text is user facing and
// part of the contract: do not reword it without a matching release note.
const (
	codeUnreachable = "UPD-101"
	codeTimeout     = "UPD-102"
	codeForbidden   = "UPD-403"
	codeNotFound    = "UPD-404"
	codeServer      = "UPD-500"
	codeBadManifest = "UPD-901"
	codeDownload    = "UPD-902"
	codeUnsafeURL   = "UPD-903"
)

var updateMessages = map[string]string{
	codeUnreachable: "无法连接更新服务器，请检查网络后重试。",
	codeTimeout:     "连接更新服务器超时，请稍后重试。",
	codeForbidden:   "GitHub 拒绝访问（可能触发频率限制），请稍后重试。",
	codeNotFound:    "还没有可用的桌面版本。",
	codeServer:      "GitHub 服务暂时不可用，请稍后重试。",
	codeBadManifest: "更新信息格式异常，请稍后重试或手动下载。",
	codeDownload:    "更新文件下载失败，请稍后重试。",
	codeUnsafeURL:   "更新地址不安全，已拒绝下载。",
}

// updateError is an update failure as the user sees it: a stable code, the
// Chinese explanation it names, and the original error (truncated) for
// diagnosis.
type updateError struct {
	Code string
	Err  error
}

func (e *updateError) Error() string {
	message := updateMessages[e.Code]
	if e.Err == nil {
		return e.Code + " " + message
	}
	return e.Code + " " + message + "：" + truncateError(e.Err.Error())
}

// Unwrap keeps the original error available to errors.Is and errors.As.
func (e *updateError) Unwrap() error { return e.Err }

func newUpdateError(code string, err error) *updateError {
	return &updateError{Code: code, Err: err}
}

// truncateError shortens an original error to maxRawErrorRunes runes so a
// server response, or a redirected URL, cannot fill the update window.
func truncateError(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= maxRawErrorRunes {
		return s
	}
	return string([]rune(s)[:maxRawErrorRunes]) + "…"
}

// updateSource is MyGo's UpdateSource over releases.atom and the signed
// manifests of the desktop releases. Its fields are configurable so tests
// can point it at a TLS test server.
type updateSource struct {
	atomURL      string
	downloadBase string
	// manifestClient fetches the feed and the manifest with a timeout;
	// downloadClient fetches the archive without one.
	manifestClient *http.Client
	downloadClient *http.Client
	goos           string
	goarch         string
}

// defaultUpdateSource is the source the app installs before the updater
// plugin: GitHub's release feed for the running platform.
func defaultUpdateSource() *updateSource {
	manifestClient, downloadClient := updateClients()
	return &updateSource{
		atomURL:        defaultAtomURL,
		downloadBase:   defaultDownloadBase,
		manifestClient: manifestClient,
		downloadClient: downloadClient,
		goos:           runtime.GOOS,
		goarch:         runtime.GOARCH,
	}
}

// updateClients returns the atom/manifest client with a timeout and the
// download client without one. Both go through the system proxy, as MyGo's
// own updater does, and both only follow HTTPS redirects.
func updateClients() (manifest, download *http.Client) {
	return &http.Client{
		Transport:     netproxy.Transport().Clone(),
		Timeout:       requestTimeout,
		CheckRedirect: checkUpdateRedirect,
	}, &http.Client{
		Transport:     netproxy.Transport().Clone(),
		CheckRedirect: checkUpdateRedirect,
	}
}

// errInsecureRedirect marks a redirect that would leave HTTPS; transport
// errors map it to UPD-903 instead of a generic network failure.
var errInsecureRedirect = errors.New("不安全的更新跳转")

// checkUpdateRedirect allows the HTTPS redirects GitHub uses, including
// the cross-host hop to release-assets.githubusercontent.com, and stops a
// chain longer than maxRedirects.
func checkUpdateRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= maxRedirects {
		return fmt.Errorf("超过 %d 次跳转", maxRedirects)
	}
	if req.URL == nil {
		return fmt.Errorf("%w：没有目标地址", errInsecureRedirect)
	}
	if !strings.EqualFold(req.URL.Scheme, "https") || req.URL.Host == "" {
		// Redacted keeps userinfo out of the detail the user sees.
		return fmt.Errorf("%w：目标 %s", errInsecureRedirect, req.URL.Redacted())
	}
	return nil
}

// Manifest finds the newest desktop release in releases.atom and returns
// its signed manifest for the running platform.
//
// MyGo reports whether the app offers prereleases; Weeco always skips
// tags whose version contains "-" so a beta never reaches a stable user.
func (s *updateSource) Manifest(ctx context.Context, _ bool) (io.ReadCloser, error) {
	tag, err := s.latestTag(ctx)
	if err != nil {
		return nil, err
	}
	manifestURL := s.downloadBase + url.PathEscape(tag) + "/update-" + updateTarget(s.goos, s.goarch) + ".json"
	data, err := s.fetch(ctx, manifestURL, "application/json", maxManifestBytes)
	if err != nil {
		return nil, err
	}
	if err := validateManifest(data); err != nil {
		return nil, err
	}
	return io.NopCloser(bytes.NewReader(data)), nil
}

// Open downloads the archive or delta the manifest names. Only HTTPS is
// accepted, before and after redirects; GitHub's redirect to its
// release-assets host stays on HTTPS and is followed.
func (s *updateSource) Open(ctx context.Context, rawURL string) (io.ReadCloser, error) {
	u, err := url.Parse(rawURL)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		if err == nil {
			err = fmt.Errorf("URL %q 不是 https", rawURL)
		}
		return nil, newUpdateError(codeUnsafeURL, err)
	}
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	resp, err := s.do(ctx, s.downloadClient, rawURL, "", true)
	if err != nil {
		cancel()
		return nil, err
	}
	return &cancelReadCloser{ReadCloser: resp.Body, cancel: cancel}, nil
}

// latestTag returns the tag of the first desktop release in feed order,
// skipping CLI releases, other tags and prereleases.
func (s *updateSource) latestTag(ctx context.Context) (string, error) {
	data, err := s.fetch(ctx, s.atomURL, "application/atom+xml", maxAtomBytes)
	if err != nil {
		return "", err
	}
	var feed atomFeed
	if err := xml.Unmarshal(data, &feed); err != nil {
		return "", newUpdateError(codeBadManifest, err)
	}
	for _, entry := range feed.Entries {
		for _, link := range entry.Links {
			if link.Rel != "alternate" {
				continue
			}
			tag, ok := desktopTag(link.Href)
			if !ok {
				continue
			}
			// desktop-v1.0.2-beta.1 and the like are prereleases.
			if strings.Contains(strings.TrimPrefix(tag, tagPrefix), "-") {
				continue
			}
			return tag, nil
		}
	}
	return "", newUpdateError(codeNotFound, errors.New("releases.atom 中没有 desktop 版本"))
}

// fetch GETs url, enforces limit bytes and returns the body. The GET is
// idempotent, so a transient failure is retried once with a short backoff.
func (s *updateSource) fetch(ctx context.Context, rawURL, accept string, limit int64) ([]byte, error) {
	var lastErr error
	for attempt := 1; attempt <= updateAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(updateRetryBackoff):
			}
		}
		data, err := s.fetchOnce(ctx, rawURL, accept, limit)
		if err == nil {
			return data, nil
		}
		lastErr = err
		if !updateRetryable(err) {
			return nil, err
		}
	}
	return nil, lastErr
}

// updateRetryable reports whether a failed feed or manifest GET may be
// retried. Connection failures, timeouts and 5xx are non-deterministic; 403,
// 429, 404 and manifest validation failures are facts the retry cannot fix.
func updateRetryable(err error) bool {
	var ue *updateError
	if !errors.As(err, &ue) {
		return false
	}
	switch ue.Code {
	case codeUnreachable, codeTimeout, codeServer:
		return true
	}
	return false
}

// fetchOnce performs one GET, enforces limit bytes and returns the body.
func (s *updateSource) fetchOnce(ctx context.Context, rawURL, accept string, limit int64) ([]byte, error) {
	resp, err := s.do(ctx, s.manifestClient, rawURL, accept, false)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, transportError(err)
	}
	if int64(len(data)) > limit {
		return nil, newUpdateError(codeBadManifest, fmt.Errorf("响应超过 %d 字节", limit))
	}
	return data, nil
}

// do sends the request and turns transport and HTTP status failures into
// updateError. The caller closes resp.Body.
func (s *updateSource) do(ctx context.Context, client *http.Client, rawURL, accept string, download bool) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		if download {
			return nil, newUpdateError(codeDownload, err)
		}
		return nil, newUpdateError(codeBadManifest, err)
	}
	req.Header.Set("User-Agent", userAgent)
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, transportError(err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		resp.Body.Close()
		return nil, statusError(resp.StatusCode, download)
	}
	return resp, nil
}

// transportError classifies a failed request: a timeout is UPD-102 and
// any other network failure, such as DNS or a refused connection, is
// UPD-101. A canceled context is returned as is; the caller ignores it.
func transportError(err error) error {
	if errors.Is(err, errInsecureRedirect) {
		// *url.Error prints the request URL, userinfo included, around the
		// CheckRedirect error; report only a redacted target.
		var ue *url.Error
		if errors.As(err, &ue) && ue.URL != "" {
			if u, perr := url.Parse(ue.URL); perr == nil {
				return newUpdateError(codeUnsafeURL, fmt.Errorf("%w：目标 %s", errInsecureRedirect, u.Redacted()))
			}
		}
		return newUpdateError(codeUnsafeURL, errInsecureRedirect)
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return newUpdateError(codeTimeout, err)
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return newUpdateError(codeTimeout, err)
	}
	return newUpdateError(codeUnreachable, err)
}

// statusError maps a non-2xx response. A missing archive is a download
// failure (UPD-902), not "no desktop release"; a missing feed or manifest
// is UPD-404.
func statusError(status int, download bool) error {
	var code string
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden ||
		status == http.StatusProxyAuthRequired || status == http.StatusTooManyRequests:
		code = codeForbidden
	case status >= 500:
		code = codeServer
	case status == http.StatusNotFound || status == http.StatusGone:
		if download {
			code = codeDownload
		} else {
			code = codeNotFound
		}
	default:
		if download {
			code = codeDownload
		} else {
			code = codeBadManifest
		}
	}
	return newUpdateError(code, fmt.Errorf("HTTP %d %s", status, http.StatusText(status)))
}

// updateTarget is the manifest name of a platform: macOS ships one
// universal build, the other systems one build per OS and architecture.
func updateTarget(goos, goarch string) string {
	if goos == "darwin" {
		return "darwin-universal"
	}
	return goos + "-" + goarch
}

// desktopTag extracts the tag from a release page URL, reporting false for
// CLI releases and for tags that are not desktop releases.
func desktopTag(href string) (string, bool) {
	if !strings.HasPrefix(href, tagURLPrefix+tagPrefix) {
		return "", false
	}
	tag := strings.TrimPrefix(href, tagURLPrefix)
	version := strings.TrimPrefix(tag, tagPrefix)
	// desktop-vNext and the like are not versions.
	if version == "" || version[0] < '0' || version[0] > '9' {
		return "", false
	}
	return tag, true
}

// updateManifest is the subset of MyGo's manifest the app validates before
// handing the bytes to the updater, which verifies the signature.
type updateManifest struct {
	Version   string `json:"version"`
	URL       string `json:"url"`
	Signature string `json:"signature"`
	Size      int64  `json:"size"`
}

// validateManifest rejects a manifest the updater cannot act on: missing or
// empty fields, a non-positive size, or an archive URL that is not HTTPS.
func validateManifest(data []byte) error {
	var m updateManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return newUpdateError(codeBadManifest, err)
	}
	switch {
	case strings.TrimSpace(m.Version) == "":
		return newUpdateError(codeBadManifest, errors.New("清单缺少 version"))
	case strings.TrimSpace(m.URL) == "":
		return newUpdateError(codeBadManifest, errors.New("清单缺少 url"))
	case strings.TrimSpace(m.Signature) == "":
		return newUpdateError(codeBadManifest, errors.New("清单缺少 signature"))
	case m.Size <= 0:
		return newUpdateError(codeBadManifest, errors.New("清单的 size 不是正数"))
	}
	u, err := url.Parse(m.URL)
	if err != nil {
		return newUpdateError(codeBadManifest, err)
	}
	if !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		return newUpdateError(codeBadManifest, fmt.Errorf("清单的 url 不是 https：%s", m.URL))
	}
	return nil
}

// atomFeed is the part of the Atom feed the app reads.
type atomFeed struct {
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Links []atomLink `xml:"link"`
}

type atomLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
}

// cancelReadCloser releases the download's context timeout when the body
// closes.
type cancelReadCloser struct {
	io.ReadCloser
	cancel context.CancelFunc
}

// Read wraps a mid-download failure in the matching Chinese code: a
// timeout is UPD-102, a truncated or reset body is UPD-902. EOF and a
// canceled context pass through, as MyGo uses them to stop.
func (r *cancelReadCloser) Read(p []byte) (int, error) {
	n, err := r.ReadCloser.Read(p)
	if err == nil || errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) {
		return n, err
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return n, newUpdateError(codeTimeout, err)
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return n, newUpdateError(codeTimeout, err)
	}
	return n, newUpdateError(codeDownload, err)
}

func (r *cancelReadCloser) Close() error {
	err := r.ReadCloser.Close()
	r.cancel()
	return err
}
