//nolint:testpackage
package scan

import (
	"path/filepath"
	"regexp"
	"testing"

	"github.com/reglint/reglint/internal/rules"
)

func TestPrefilterSkipsContentWithoutRequiredLiteral(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		pattern string
		content string
	}{
		{
			name:    "case-insensitive alternation",
			pattern: `(?i)(api[_-]?key|secret|token|password)\s*[:=]\s*[\w+/+-]{16,}`,
			content: "func handle(ctx context.Context) error { return nil }",
		},
		{name: "case-sensitive literal", pattern: `AKIA[0-9A-Z]{16}`, content: "prefix"},
		{
			name:    "literal after optional group",
			pattern: `-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----`,
			content: `const banner = "hello"`,
		},
		{name: "anchors around literal", pattern: `\b(md5|sha1)\b`, content: "hash := sha256.Sum(data)"},
		{name: "longest literal wins over a folded class", pattern: `[Tt]odo`, content: "toto"},
		{name: "repeat at least once", pattern: `x{3,}`, content: "yy"},
		{name: "flag scoped to a group", pattern: `(?i:abc)def`, content: "abddef ghi"},
		{name: "capture group", pattern: `version\s*[:=]\s*v(\d+\.\d+)`, content: "release = latest"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			regex := regexp.MustCompile(tc.pattern)
			if regex.MatchString(tc.content) {
				t.Fatalf("fixture must not match the regex: %q", tc.content)
			}
			if newPrefilter(regex).mayMatch(tc.content, foldCopy(tc.content)) {
				t.Fatalf("expected content without the required literal to be skipped: %q", tc.content)
			}
		})
	}
}

func TestPrefilterAlwaysRunsWithoutRequiredLiteral(t *testing.T) {
	t.Parallel()

	for _, pattern := range []string{`(a|b)+`, `a*`, `.`, `\d+`, `(abc|)`, `(?i)ñ`, `\x{FFFD}`} {
		regex := regexp.MustCompile(pattern)
		if !newPrefilter(regex).mayMatch("zzz", foldCopy("zzz")) {
			t.Errorf("pattern %q requires no usable literal: nothing may be skipped", pattern)
		}
	}
}

func TestPrefilterNeverSkipsMatchingContent(t *testing.T) {
	t.Parallel()

	patterns := []string{
		`(?i)token`, `(?i)secret`, `(?i)k`, `(?i)s`, `(?i)key`, `token`, `(?i)(api[_-]?key|secret)`, `\b(md5|sha1)\b`,
		`TODO|FIXME`, `AKIA[0-9A-Z]{16}`, `-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----`, `[Tt]odo`, `x{3,}`,
		`x{0,3}`, `(a|b)+`, `(a|b)*`, `a*`, `(abc|)`, `^abc$`, `(?m)^abc`, `(?i:abc)def`, `ab[cd]ef`, `ab(?:c|d)ef`,
		`pass(?:word|wd)`, `\d+ items`, `foo.bar`, `(?s)a.b`, `\Qa+b\E`, `(?i)A.B.C`, `ñ`, `(?i)ñ`, `\x{FFFD}`,
		`(?:)`, `.`, `(ab)|(cd)`, `a(?:bc)?d`, `(?:abc)+`, `abc{2,}`, `[\w.-]+@[\w.-]+`, `(?i)sha1`, `(?i)K\.K`,
	}
	contents := []string{
		"", "a", "ab", "abc", "ABC", "aBc", "AbC def", "abddef", "to\u212Aen", "\u017Fecret", "KELVIN \u212A",
		"tocken", "token=abc", "TOKEN=ABC", "password", "passwd", "xx", "xxx", "xxxx", "md5", "MD5", "sha1", "sha256",
		"TODO", "FIXME", "todo", "AKIAABCDEFGHIJKLMNOP",
		"-----BEGIN RSA PRIVATE KEY-----", "-----BEGIN OPENSSH PRIVATE KEY-----",
		"Todoroki", "toto", "password1", "12 items", "foo bar", "foo\nbar", "a+b", "a-b", "ñ", "Ñ", "Ñandú", "\xff\xfe",
		"ab\xffcd", "a\nb", " a ", "-", "--", "\uFFFD", "ab\uFFFDcd", "abcbc", "user@example.com", "zzz", "a\u212Ab",
		"ab\ufffd", "abcc", "abcd", "ab\u017F", "ab\uFFFDcd", "K.K", "\u212A.\u212A", "k.\u212A",
	}
	for _, pattern := range patterns {
		regex, err := regexp.Compile(pattern)
		if err != nil {
			t.Fatalf("pattern %q does not compile: %v", pattern, err)
		}
		filter := newPrefilter(regex)
		for _, content := range contents {
			if regex.MatchString(content) && !filter.mayMatch(content, foldCopy(content)) {
				t.Errorf("pattern %q matches %q but the prefilter skips it", pattern, content)
			}
		}
	}
}

func TestFoldCopyLowersASCIIAndExoticRunes(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"Token=AbC":           "token=abc",
		"Zulu Zone":           "zulu zone",
		"to\u212Aen":          "token",
		"\u017Fecret":         "secret",
		"Ñandú \u212A \u017F": "Ñandú k s",
		"":                    "",
	}
	for content, want := range cases {
		if got := foldCopy(content); got != want {
			t.Errorf("foldCopy(%q) = %q, want %q", content, got, want)
		}
	}
}

func TestScanEntryMatchesCaseInsensitiveRule(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFileWithContent(t, filepath.Join(root, "sample.txt"), "TODO: Zed\nnothing to see")
	entry := fileEntry{root: root, relPath: "sample.txt"}
	compiled, err := compileRules([]rules.Rule{
		{Message: "Todo: $0", Regex: `(?i)todo`, Severity: "info"},
	}, []string{"**/*"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := scanEntry(entry, compiled, 0, false, nil)
	if len(result.matches) != 1 || result.matches[0].Line != 1 || result.matches[0].MatchText != "TODO" {
		t.Fatalf("expected the case-insensitive rule to match once, got %+v", result.matches)
	}
}

func TestScanEntrySkippedRuleDoesNotHideOtherRules(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	writeFileWithContent(t, filepath.Join(root, "sample.txt"), "abc")
	entry := fileEntry{root: root, relPath: "sample.txt"}
	compiled, err := compileRules([]rules.Rule{
		{Message: "AWS key", Regex: `AKIA[0-9A-Z]{16}`, Severity: "error"},
		{Message: "Found $0", Regex: "abc", Severity: "warning"},
	}, []string{"**/*"}, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result := scanEntry(entry, compiled, 0, false, nil)
	if len(result.matches) != 1 || result.matches[0].Message != "Found abc" {
		t.Fatalf("expected the second rule to report its match, got %+v", result.matches)
	}
}
