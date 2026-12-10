package commands

import (
	"strings"
	"testing"
)

func TestReportDigestProjectsLeadingParagraph(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"skips title and keeps paragraph", "# 报告\n\n完成登录页，测试通过。\n未验证：移动端。\n\n细节", "完成登录页，测试通过。 未验证：移动端。"},
		{"caps lines", "一\n二\n三\n四", "一 二 三"},
		{"skips leading blank lines", "\n\n结论。", "结论。"},
		{"empty report", " \n# \n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := reportDigest([]byte(tc.input)); got != tc.want {
				t.Fatalf("digest = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestReportDigestTruncatesAfterRuneBudget(t *testing.T) {
	got := reportDigest([]byte(strings.Repeat("结", digestMaxRunes+10)))
	runes := []rune(got)
	if len(runes) != digestMaxRunes+1 || runes[digestMaxRunes] != '…' {
		t.Fatalf("digest runes = %d, tail = %q", len(runes), string(runes[len(runes)-1]))
	}
}
