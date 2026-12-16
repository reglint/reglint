//nolint:testpackage
package scan

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/reglint/reglint/internal/rules"
)

// benchTemplates shape the corpus lines; the hit templates hold the words the rule literals are built from.
var (
	benchTemplates = []string{
		"func %s(ctx context.Context, %s string) (*%s, error) {",
		"\tif err := %s.%s(ctx, %s); err != nil {",
		"\t\treturn nil, fmt.Errorf(\"%s: %%w\", err)",
		"\t}",
		"\t%s := %s.%s(%s)",
		"\treturn &%s{ID: %s, Name: %s}, nil",
		"}",
		"const %s = \"%s\"",
	}
	benchHitTemplates = []string{
		"password := \"%s%s\"",
		"sum := md5.Sum(data)",
		"// TODO: %s",
		"accessKey := \"AKIA\" + %s",
	}
)

// benchRules returns the five rules of a typical secrets-and-todos pack, then extra synthetic ones.
func benchRules(extra int) []rules.Rule {
	pack := make([]rules.Rule, 0, 5+extra)
	pack = append(pack,
		rules.Rule{
			Message:  "Token: $1",
			Regex:    `(?i)(api[_-]?key|secret|token|password)\s*[:=]\s*[A-Za-z0-9_/+-]{16,}`,
			Severity: "error",
		},
		rules.Rule{Message: "AWS key", Regex: `AKIA[0-9A-Z]{16}`, Severity: "error"},
		rules.Rule{Message: "Private key block", Regex: `-----BEGIN (RSA |EC |OPENSSH )?PRIVATE KEY-----`, Severity: "error"},
		rules.Rule{Message: "Todo: $0", Regex: `TODO|FIXME`, Severity: "info"},
		rules.Rule{Message: "Weak hash: $1", Regex: `\b(md5|sha1)\b`, Severity: "warning"},
	)
	for i := range extra {
		pack = append(pack, rules.Rule{
			Message:  fmt.Sprintf("Rule %d: $1", i),
			Regex:    fmt.Sprintf(`(?i)(pattern%d[_-]?key|secret%d|marker%d)\s*[:=]\s*[A-Za-z0-9_/+-]{8,}`, i, i, i),
			Severity: "error",
		})
	}

	return pack
}

func benchWord(rnd *rand.Rand) string {
	const alphabet = "abcdefghijklmnopqrstuvwxyz"

	runes := make([]rune, 8+rnd.IntN(8))
	for i := range runes {
		runes[i] = rune(alphabet[rnd.IntN(len(alphabet))])
	}

	return string(runes)
}

// benchLine fills the %s verbs of a template with random lower-case words.
func benchLine(template string, rnd *rand.Rand) string {
	args := make([]any, 0, strings.Count(template, "%s"))
	for range strings.Count(template, "%s") {
		args = append(args, benchWord(rnd))
	}

	return fmt.Sprintf(template, args...) + "\n"
}

// writeBenchCorpus writes source-like files. Every eighth file starts with one line per hit
// template; the rest hold none of the hit words, as in a real repository.
func writeBenchCorpus(b *testing.B, root string) ([]fileEntry, int64) {
	b.Helper()

	const files = 60
	const linesPerFile = 120
	const filesPerHitFile = 8

	rnd := rand.New(rand.NewPCG(7, 11))
	entries := make([]fileEntry, 0, files)
	var total int64
	for i := range files {
		var content strings.Builder
		hitFile := i%filesPerHitFile == filesPerHitFile-1
		for lineNumber := range linesPerFile {
			template := benchTemplates[rnd.IntN(len(benchTemplates))]
			if hitFile && lineNumber < len(benchHitTemplates) {
				template = benchHitTemplates[lineNumber]
			}
			content.WriteString(benchLine(template, rnd))
		}
		path := filepath.Join(root, fmt.Sprintf("file%03d.go", i))
		if err := os.WriteFile(path, []byte(content.String()), 0o644); err != nil {
			b.Fatal(err)
		}
		entries = append(entries, fileEntry{root: root, relPath: filepath.Base(path)})
		total += int64(content.Len())
	}

	return entries, total
}

func benchmarkScanEntry(b *testing.B, pack []rules.Rule) {
	b.Helper()

	entries, total := writeBenchCorpus(b, b.TempDir())
	compiled, err := compileRules(pack, []string{"**/*"}, []string{"**/.git/**"})
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(total)
	b.ResetTimer()
	for range b.N {
		for _, entry := range entries {
			result := scanEntry(entry, compiled, 0, false, nil)
			if result.err != nil {
				b.Fatal(result.err)
			}
		}
	}
}

func BenchmarkScanEntry(b *testing.B) {
	for _, tc := range []struct {
		name  string
		extra int
	}{
		{name: "rules=5", extra: 0},
		{name: "rules=40", extra: 35},
	} {
		b.Run(tc.name, func(b *testing.B) {
			benchmarkScanEntry(b, benchRules(tc.extra))
		})
	}
}
