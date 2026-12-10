package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// atomXML builds a feed whose entries link to the given release pages, in
// order.
func atomXML(hrefs ...string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>`)
	b.WriteString(`<feed xmlns="http://www.w3.org/2005/Atom">`)
	for i, href := range hrefs {
		fmt.Fprintf(&b, `<entry><title>release %d</title><link rel="alternate" type="text/html" href="%s"/></entry>`, i, href)
	}
	b.WriteString(`</feed>`)
	return b.String()
}

func releaseURL(tag string) string { return tagURLPrefix + tag }

// sourceAt points a test source at a TLS server that serves the feed at
// /releases.atom and assets under /releases/download/.
func sourceAt(srv *httptest.Server) *updateSource {
	// Keep the production redirect policy while trusting the test server's
	// certificate.
	transport := srv.Client().Transport
	return &updateSource{
		atomURL:      srv.URL + "/releases.atom",
		downloadBase: srv.URL + "/releases/download/",
		manifestClient: &http.Client{
			Transport:     transport,
			Timeout:       requestTimeout,
			CheckRedirect: checkUpdateRedirect,
		},
		downloadClient: &http.Client{
			Transport:     transport,
			CheckRedirect: checkUpdateRedirect,
		},
		goos:   "darwin",
		goarch: "arm64",
	}
}

func validManifest() []byte {
	data, err := json.Marshal(updateManifest{
		Version:   "1.0.1",
		URL:       "https://example.com/weeco.zip",
		Signature: "c2lnbmF0dXJl",
		Size:      42,
	})
	if err != nil {
		panic(err)
	}
	return data
}

// requireUpdateCode asserts err is an updateError with code and the
// matching Chinese message.
func requireUpdateCode(t *testing.T, err error, want string) *updateError {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s", want)
	}
	var ue *updateError
	if !errors.As(err, &ue) {
		t.Fatalf("error %v (%T) is not *updateError, want %s", err, err, want)
	}
	if ue.Code != want {
		t.Fatalf("code = %q, want %q (error: %v)", ue.Code, want, err)
	}
	if !strings.HasPrefix(err.Error(), want+" "+updateMessages[want]) {
		t.Fatalf("Error() = %q, want prefix %q", err.Error(), want+" "+updateMessages[want])
	}
	return ue
}

func TestManifestPicksFirstDesktopRelease(t *testing.T) {
	var manifestPath string
	manifest := validManifest()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/releases.atom":
			io.WriteString(w, atomXML(
				releaseURL("v9.9.9"),
				releaseURL("app-v2.0.0"),
				releaseURL("desktop-v1.0.1"),
				releaseURL("desktop-v1.0.2"),
			))
		case strings.HasPrefix(r.URL.Path, "/releases/download/"):
			manifestPath = r.URL.Path
			w.Write(manifest)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	s := sourceAt(srv)
	rc, err := s.Manifest(context.Background(), false)
	if err != nil {
		t.Fatalf("Manifest: %v", err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	if string(got) != string(manifest) {
		t.Errorf("manifest = %q, want %q", got, manifest)
	}
	wantPath := "/releases/download/desktop-v1.0.1/update-darwin-universal.json"
	if manifestPath != wantPath {
		t.Errorf("manifest path = %q, want %q", manifestPath, wantPath)
	}
}

func TestManifestSkipsPrereleaseTags(t *testing.T) {
	var manifestPath string
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/releases.atom":
			io.WriteString(w, atomXML(
				releaseURL("desktop-v1.0.2-beta.1"),
				releaseURL("desktop-v1.0.2-beta.2"),
				releaseURL("v1.0.0"),
				releaseURL("desktop-v1.0.1"),
			))
		case strings.HasPrefix(r.URL.Path, "/releases/download/"):
			manifestPath = r.URL.Path
			w.Write(validManifest())
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	if _, err := sourceAt(srv).Manifest(context.Background(), false); err != nil {
		t.Fatalf("Manifest: %v", err)
	}
	wantPath := "/releases/download/desktop-v1.0.1/update-darwin-universal.json"
	if manifestPath != wantPath {
		t.Errorf("manifest path = %q, want %q", manifestPath, wantPath)
	}
}

func TestManifestNoDesktopRelease(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, atomXML(
			releaseURL("v1.0.0"),
			releaseURL("cli-v1.0.0"),
			"https://github.com/zhangyingwei/weeco/releases/tag/other",
		))
	}))
	defer srv.Close()

	_, err := sourceAt(srv).Manifest(context.Background(), false)
	requireUpdateCode(t, err, codeNotFound)
}

func TestManifestAtomStatus(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusForbidden, codeForbidden},
		{http.StatusNotFound, codeNotFound},
		{http.StatusInternalServerError, codeServer},
		{http.StatusServiceUnavailable, codeServer},
		{http.StatusUnauthorized, codeForbidden},
		{http.StatusProxyAuthRequired, codeForbidden},
		{http.StatusTooManyRequests, codeForbidden},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				io.WriteString(w, "denied")
			}))
			defer srv.Close()

			_, err := sourceAt(srv).Manifest(context.Background(), false)
			requireUpdateCode(t, err, tc.code)
		})
	}
}

func TestManifestRejectsBadJSON(t *testing.T) {
	tooLarge := strings.Repeat(" ", maxManifestBytes+1)
	for _, tc := range []struct {
		name string
		body string
	}{
		{"invalid json", `{"version":`},
		{"missing version", `{"url":"https://example.com/a.zip","signature":"sig","size":42}`},
		{"missing url", `{"version":"1.0.1","signature":"sig","size":42}`},
		{"missing signature", `{"version":"1.0.1","url":"https://example.com/a.zip","size":42}`},
		{"zero size", `{"version":"1.0.1","url":"https://example.com/a.zip","signature":"sig","size":0}`},
		{"negative size", `{"version":"1.0.1","url":"https://example.com/a.zip","signature":"sig","size":-1}`},
		{"insecure url", `{"version":"1.0.1","url":"http://example.com/a.zip","signature":"sig","size":42}`},
		{"oversized", tooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/releases.atom" {
					io.WriteString(w, atomXML(releaseURL("desktop-v1.0.1")))
					return
				}
				io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			_, err := sourceAt(srv).Manifest(context.Background(), false)
			requireUpdateCode(t, err, codeBadManifest)
		})
	}
}

func TestOpenRejectsInsecureURL(t *testing.T) {
	_, err := defaultUpdateSource().Open(context.Background(), "http://example.com/weeco.zip")
	requireUpdateCode(t, err, codeUnsafeURL)

	_, err = defaultUpdateSource().Open(context.Background(), "file:///tmp/weeco.zip")
	requireUpdateCode(t, err, codeUnsafeURL)
}

func TestOpenHTTPStatus(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{
		{http.StatusUnauthorized, codeForbidden},
		{http.StatusForbidden, codeForbidden},
		{http.StatusProxyAuthRequired, codeForbidden},
		{http.StatusTooManyRequests, codeForbidden},
		{http.StatusNotFound, codeDownload},
		{http.StatusGone, codeDownload},
		{http.StatusInternalServerError, codeServer},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			s := sourceAt(srv)
			_, err := s.Open(context.Background(), srv.URL+"/releases/download/desktop-v1.0.1/weeco.zip")
			requireUpdateCode(t, err, tc.code)
		})
	}
}

func TestRejectsInsecureRedirect(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://user:s3cr3t@insecure.example/update", http.StatusFound)
	}))
	defer srv.Close()

	s := sourceAt(srv)
	_, err := s.Manifest(context.Background(), false)
	requireUpdateCode(t, err, codeUnsafeURL)
	if !errors.Is(err, errInsecureRedirect) {
		t.Errorf("Manifest error %v does not wrap errInsecureRedirect", err)
	}

	_, err = s.Open(context.Background(), srv.URL+"/releases/download/desktop-v1.0.1/weeco.zip")
	requireUpdateCode(t, err, codeUnsafeURL)
	if !errors.Is(err, errInsecureRedirect) {
		t.Errorf("Open error %v does not wrap errInsecureRedirect", err)
	}
	if strings.Contains(err.Error(), "s3cr3t") {
		t.Errorf("Open error leaks the redirect password: %v", err)
	}
}

func TestRedirectLimit(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, srv.URL+r.URL.Path, http.StatusFound)
	}))
	defer srv.Close()

	_, err := sourceAt(srv).Open(context.Background(), srv.URL+"/loop.zip")
	if err == nil {
		t.Fatal("got nil error, want a redirect limit error")
	}
	if strings.Contains(err.Error(), codeUnsafeURL) {
		t.Errorf("redirect loop error = %v, want a transport error, not %s", err, codeUnsafeURL)
	}
}

func TestOpenTruncatedBody(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "100")
		io.WriteString(w, "short")
	}))
	defer srv.Close()

	rc, err := sourceAt(srv).Open(context.Background(), srv.URL+"/weeco.zip")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	_, err = io.ReadAll(rc)
	requireUpdateCode(t, err, codeDownload)
}

func TestManifestRejectsNonVersionDesktopTag(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, atomXML(
			releaseURL("desktop-vNext"),
			releaseURL("desktop-v"),
			releaseURL("v1.0.0"),
		))
	}))
	defer srv.Close()

	_, err := sourceAt(srv).Manifest(context.Background(), false)
	requireUpdateCode(t, err, codeNotFound)
}

func TestOpenDownloads(t *testing.T) {
	content := []byte("archive bytes")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != userAgent {
			t.Errorf("User-Agent = %q, want %q", r.Header.Get("User-Agent"), userAgent)
		}
		w.Write(content)
	}))
	defer srv.Close()

	rc, err := sourceAt(srv).Open(context.Background(), srv.URL+"/weeco.zip")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("body = %q, want %q", got, content)
	}
}

func TestUpdateTarget(t *testing.T) {
	for _, tc := range []struct {
		goos, goarch, want string
	}{
		{"darwin", "arm64", "darwin-universal"},
		{"darwin", "amd64", "darwin-universal"},
		{"windows", "amd64", "windows-amd64"},
		{"linux", "arm64", "linux-arm64"},
	} {
		if got := updateTarget(tc.goos, tc.goarch); got != tc.want {
			t.Errorf("updateTarget(%q, %q) = %q, want %q", tc.goos, tc.goarch, got, tc.want)
		}
	}
}

func TestUpdateErrorMessageTruncates(t *testing.T) {
	err := newUpdateError(codeUnreachable, errors.New(strings.Repeat("x", 1000)))
	msg := err.Error()
	if !strings.HasPrefix(msg, "UPD-101 无法连接更新服务器，请检查网络后重试。：") {
		t.Fatalf("Error() = %q", msg)
	}
	if n := len([]rune(msg)); n > maxRawErrorRunes+64 {
		t.Errorf("Error() has %d runes, want the raw part truncated to %d", n, maxRawErrorRunes)
	}
}
