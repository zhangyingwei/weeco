package commands

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"weeco/internal/desktop"
	"weeco/internal/sysutil"
)

var versionToken = regexp.MustCompile(`\d+(?:\.\d+)+`)

// checkHerdrVersion reads `herdr --version` before start creates or changes a
// run. A parsed version below desktop.MinHerdrVersion is a hard error. A probe
// that fails or does not parse only warns: the start itself will surface the
// real Herdr error, and doctor still reports compatibility as unverified.
func checkHerdrVersion() error {
	res, err := sysutil.Run([]string{"herdr", "--version"}, "", 5*time.Second, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "weeco: warning: cannot read herdr version: %v\n", err)
		return nil
	}
	if res.TimedOut || res.ExitCode != 0 {
		fmt.Fprintln(os.Stderr, "weeco: warning: `herdr --version` failed; Herdr compatibility is unverified")
		return nil
	}
	current := versionToken.FindString(res.Stdout)
	if current == "" {
		fmt.Fprintln(os.Stderr, "weeco: warning: cannot parse the herdr version; compatibility unverified")
		return nil
	}
	if less, known := versionLess(current, desktop.MinHerdrVersion); known && less {
		return fmt.Errorf("Herdr %s is too old; weeco start needs Herdr %s or newer. Run `herdr update`, restart Herdr, then retry", current, desktop.MinHerdrVersion)
	}
	return nil
}

// versionLess compares dotted numeric versions. known is false when either
// side cannot be parsed; callers must not claim compatibility in that case.
func versionLess(a, b string) (less, known bool) {
	av, aok := parseVersionParts(a)
	bv, bok := parseVersionParts(b)
	if !aok || !bok {
		return false, false
	}
	for i := 0; i < len(av) || i < len(bv); i++ {
		var x, y int
		if i < len(av) {
			x = av[i]
		}
		if i < len(bv) {
			y = bv[i]
		}
		if x != y {
			return x < y, true
		}
	}
	return false, true
}

func parseVersionParts(v string) ([]int, bool) {
	token := versionToken.FindString(v)
	if token == "" {
		return nil, false
	}
	parts := strings.Split(token, ".")
	out := make([]int, 0, len(parts))
	for _, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil {
			return nil, false
		}
		out = append(out, n)
	}
	return out, true
}
