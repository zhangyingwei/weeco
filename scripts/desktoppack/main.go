// Command desktoppack stages the weeco CLI and the weeco skill into
// desktop/resources for the MyGo desktop app, and checks that the app, CLI
// and skill versions agree with the build outputs.
//
// The app ships one CLI per platform. mygo build merges only the platform
// directories it builds for (resources/<goos>-<goarch>), so the same
// resources directory serves every target without one platform's binary
// leaking into another's app.
//
// Usage:
//
//	go run ./scripts/desktoppack stage   [-root DIR] [-platforms LIST] [-go PATH]
//	go run ./scripts/desktoppack check   [-root DIR] [-require LIST] [-no-exec]
//	go run ./scripts/desktoppack verify  [-root DIR] [-dist DIR] [-platforms LIST]
package main

import (
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	versionFileName = "VERSION"
	desktopRel      = "desktop"
	resourcesRel    = "desktop/resources"
	packRel         = "desktop/.pack"
	sourceSkillsRel = "internal/assets/files/skills/weeco"
	versionJSONName = "version.json"
	cliRel          = "cli/weeco" // resource dir of the CLI, next to skills/
	metaSchema      = 1
)

// matrixPlatforms are the mygo platforms the app ships: darwin/universal
// combines darwin-arm64 and darwin-amd64.
var matrixPlatforms = []string{
	"darwin/universal",
	"windows/amd64",
	"windows/arm64",
	"linux/amd64",
	"linux/arm64",
}

// stagedPlatforms are the resource directories those mygo platforms read.
var stagedPlatforms = []string{
	"darwin/arm64",
	"darwin/amd64",
	"windows/amd64",
	"windows/arm64",
	"linux/amd64",
	"linux/arm64",
}

// meta is desktop/resources/version.json, read by the app at runtime
// through mygo.PathResources.
type meta struct {
	Schema        int    `json:"schema"`
	AppVersion    string `json:"appVersion"`
	CLIVersion    string `json:"cliVersion"`
	SkillsVersion string `json:"skillsVersion"`
	SkillsHash    string `json:"skillsHash"`
}

// sidecar is desktop/.pack/<goos>-<goarch>.json, the proof of what the
// staging step wrote; it never ships with the app.
type sidecar struct {
	Schema     int    `json:"schema"`
	Platform   string `json:"platform"`
	GOOS       string `json:"goos"`
	GOARCH     string `json:"goarch"`
	CLIVersion string `json:"cliVersion"`
	SHA256     string `json:"sha256"`
	Size       int64  `json:"size"`
}

type target struct {
	GOOS   string
	GOARCH string
}

func (t target) dir() string    { return t.GOOS + "-" + t.GOARCH }
func (t target) String() string { return t.GOOS + "/" + t.GOARCH }
func (t target) exeName() string {
	if t.GOOS == "windows" {
		return "weeco.exe"
	}
	return "weeco"
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "desktoppack: want stage, check or verify")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "stage":
		err = runStage(os.Args[2:])
	case "check":
		err = runCheck(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "-h", "--help", "help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "desktoppack: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "desktoppack:", err)
		os.Exit(1)
	}
}

const usage = `usage:
  desktoppack stage  [-root DIR] [-platforms LIST] [-go PATH] [-version V]
  desktoppack check  [-root DIR] [-require LIST] [-no-exec]
  desktoppack verify [-root DIR] [-dist DIR] [-platforms LIST]

Platform lists are comma or space separated mygo platforms: goos/goarch as
darwin/universal, or a resource directory as darwin-arm64. "matrix" and
"all" name the shipped platforms, "host" this machine's.
`

// --- shared helpers -------------------------------------------------------

func parseCommon(fs *flag.FlagSet) (*string, *string) {
	root := fs.String("root", ".", "repository root")
	platforms := fs.String("platforms", "host", `platforms: "host", "matrix"/"all", or a list of goos/goarch or goos-goarch`)
	return root, platforms
}

func absRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(filepath.Join(abs, "go.mod"))
	if err != nil || info.IsDir() {
		return "", fmt.Errorf("%s is not the weeco repository root (no go.mod)", abs)
	}
	return abs, nil
}

func readVersion(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, versionFileName))
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", versionFileName, err)
	}
	v := strings.TrimSpace(string(b))
	if v == "" || strings.ContainsAny(v, " \t\n") {
		return "", fmt.Errorf("%s holds %q, want one version such as 0.12.2", versionFileName, v)
	}
	return v, nil
}

var goDefaultVersion = regexp.MustCompile(`(?m)^var Version = "([^"]+)"`)

// goVersionDefault is the version internal/commands falls back to when the
// CLI is not built with -X. The desktop app imports the same package, so
// it must equal VERSION too.
func goVersionDefault(root string) (string, error) {
	p := filepath.Join(root, "internal/commands/root.go")
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	m := goDefaultVersion.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("%s: no `var Version = \"...\"`", p)
	}
	return string(m[1]), nil
}

func skillNames() []string { return []string{"SKILL.md", "member-prompt.md", "weeco-gc.md"} }

// fontNames are the bundled faces the app registers: Inter for Latin,
// Noto Sans SC for Chinese, and JetBrains Mono for code. They are optional
// while a checkout predates them, but once staged they must reach every app.
func fontNames() []string {
	return []string{
		"Inter-Regular.ttf", "Inter-Medium.ttf", "Inter-SemiBold.ttf",
		"NotoSansSC-Variable.ttf", "JetBrainsMono-Regular.ttf",
	}
}

func fontLicenseNames() []string {
	return []string{"OFL-Inter.txt", "OFL-NotoSansSC.txt", "OFL-JetBrainsMono.txt"}
}

// hashSkills hashes the skill files in a deterministic form that shell
// tools can reproduce: for each file name in sorted order, a line
// "<name> <size>\n" followed by the file's bytes.
func hashSkills(dir string) (string, error) {
	h := sha256.New()
	for _, name := range skillNames() {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return "", fmt.Errorf("reading skill %s: %w", name, err)
		}
		fmt.Fprintf(h, "%s %d\n", name, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func fileSHA(path string) (string, int64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", 0, err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), int64(len(b)), nil
}

// parsePlatforms expands a platform list into targets to stage: a mygo
// universal target stages both of its architectures.
func parsePlatforms(spec string) ([]target, error) {
	spec = strings.TrimSpace(spec)
	switch spec {
	case "", "host":
		return []target{{GOOS: hostGOOS(), GOARCH: hostGOARCH()}}, nil
	case "matrix", "all":
		spec = strings.Join(matrixPlatforms, ",")
	}
	var out []target
	seen := map[string]bool{}
	for _, field := range strings.FieldsFunc(spec, func(r rune) bool { return r == ',' || r == ' ' }) {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		goos, goarch, ok := strings.Cut(field, "/")
		if !ok {
			if i := strings.LastIndex(field, "-"); i > 0 {
				goos, goarch = field[:i], field[i+1:]
			}
		}
		if goos == "" || goarch == "" {
			return nil, fmt.Errorf("platform %q is not goos/goarch", field)
		}
		var archs []string
		if goos == "darwin" && goarch == "universal" {
			archs = []string{"arm64", "amd64"}
		} else {
			archs = []string{goarch}
		}
		switch goos {
		case "darwin", "linux", "windows":
		default:
			return nil, fmt.Errorf("unsupported platform %q: want darwin, linux or windows", field)
		}
		for _, arch := range archs {
			t := target{GOOS: goos, GOARCH: arch}
			if !seen[t.dir()] {
				seen[t.dir()] = true
				out = append(out, t)
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no platforms in %q", spec)
	}
	return out, nil
}

func hostGOOS() string   { return envOr("DESKTOPPACK_GOOS", runtime.GOOS) }
func hostGOARCH() string { return envOr("DESKTOPPACK_GOARCH", runtime.GOARCH) }

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// parseBuildTargets parses mygo build platforms into output directory
// names, keeping darwin/universal as the one directory mygo writes.
func parseBuildTargets(spec string) ([]string, error) {
	spec = strings.TrimSpace(spec)
	switch spec {
	case "", "host":
		spec = hostGOOS() + "/" + hostGOARCH()
	case "matrix", "all":
		spec = strings.Join(matrixPlatforms, ",")
	}
	var out []string
	seen := map[string]bool{}
	for _, field := range strings.FieldsFunc(spec, func(r rune) bool { return r == ',' || r == ' ' }) {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		goos, goarch, ok := strings.Cut(field, "/")
		if !ok {
			if i := strings.LastIndex(field, "-"); i > 0 {
				goos, goarch = field[:i], field[i+1:]
			}
		}
		switch goos {
		case "darwin", "linux", "windows":
		default:
			return nil, fmt.Errorf("unsupported platform %q", field)
		}
		if goarch == "" {
			return nil, fmt.Errorf("platform %q has no architecture", field)
		}
		dir := goos + "-" + goarch
		if !seen[dir] {
			seen[dir] = true
			out = append(out, dir)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no platforms in %q", spec)
	}
	return out, nil
}

// parseRequire turns a -require list into resource directories. "matrix"
// requires every staged platform; "host" requires this machine's.
func parseRequire(spec string) ([]string, error) {
	if strings.TrimSpace(spec) == "" {
		return nil, nil
	}
	ts, err := parsePlatforms(spec)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, t := range ts {
		dirs = append(dirs, t.dir())
	}
	return dirs, nil
}

func readMeta(path string) (meta, error) {
	var m meta
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func buildinfoSettings(bi *buildinfo.BuildInfo) map[string]string {
	m := map[string]string{}
	for _, s := range bi.Settings {
		m[s.Key] = s.Value
	}
	return m
}

// mygoConfig is the part of desktop/mygo.json the build cares about. The
// app's UI and interaction settings stay the App member's.
type mygoConfig struct {
	Name             string   `json:"name"`
	Slug             string   `json:"slug"`
	Identifier       string   `json:"identifier"`
	Version          string   `json:"version"`
	Out              string   `json:"out"`
	Resources        []string `json:"resources"`
	ResourcesExclude []string `json:"resourcesExclude"`
	Updates          *struct {
		PublicKey  string `json:"publicKey"`
		GitHub     string `json:"github"`
		TagPrefix  string `json:"tagPrefix"`
		PrivateKey string `json:"privateKey"`
	} `json:"updates"`
}

func readMygoConfig(root string) (mygoConfig, string, error) {
	p := filepath.Join(root, desktopRel, "mygo.json")
	var c mygoConfig
	b, err := os.ReadFile(p)
	if err != nil {
		return c, p, fmt.Errorf("reading %s: %w", p, err)
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, p, fmt.Errorf("%s: %w", p, err)
	}
	return c, p, nil
}
