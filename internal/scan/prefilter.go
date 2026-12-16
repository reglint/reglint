package scan

import (
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// prefilter holds literals that every match of a rule's regex must contain. Content holding
// none of them cannot match, so the regex is skipped for it. Not every pattern yields a
// literal; such rules keep an empty prefilter and always run.
type prefilter struct {
	literals []requiredLiteral
}

// requiredLiteral is text that any match contains, compared without letter case when fold is set.
type requiredLiteral struct {
	text string // lower-case when fold is set
	fold bool
}

// exoticFolds maps each non-ASCII rune that folds to an ASCII letter to that letter in lower case.
var exoticFolds = exoticFoldTable()

func exoticFoldTable() [][2]string {
	var table [][2]string
	for r := 'A'; r <= 'Z'; r++ {
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next >= utf8.RuneSelf {
				table = append(table, [2]string{string(next), string(r + 'a' - 'A')})
			}
		}
	}

	return table
}

// newPrefilter derives the literals a regex requires.
func newPrefilter(regex *regexp.Regexp) prefilter {
	parsed, err := syntax.Parse(regex.String(), syntax.Perl)
	if err != nil {
		return prefilter{}
	}

	return prefilter{literals: requiredLiterals(parsed)}
}

// mayMatch reports whether content, or its foldCopy, can hold a match of the rule's regex.
func (p prefilter) mayMatch(content, folded string) bool {
	if len(p.literals) == 0 {
		return true
	}
	for _, literal := range p.literals {
		if literal.fold {
			if strings.Contains(folded, literal.text) {
				return true
			}

			continue
		}
		if strings.Contains(content, literal.text) {
			return true
		}
	}

	return false
}

// needsFold reports whether mayMatch reads the fold copy of the content.
func (p prefilter) needsFold() bool {
	return slices.ContainsFunc(p.literals, func(literal requiredLiteral) bool {
		return literal.fold
	})
}

// requiredLiterals returns literals of which every match of node holds at least one, or none
// when node can match without holding any of them.
func requiredLiterals(node *syntax.Regexp) []requiredLiteral {
	switch node.Op {
	case syntax.OpLiteral:
		return literalNodeLiterals(node)
	case syntax.OpCapture:
		return requiredLiterals(node.Sub[0])
	case syntax.OpConcat:
		return longestBranchLiterals(node.Sub)
	case syntax.OpAlternate:
		return alternativeLiterals(node.Sub)
	case syntax.OpPlus, syntax.OpRepeat:
		return repeatedLiterals(node)
	default:
		return nil
	}
}

func literalNodeLiterals(node *syntax.Regexp) []requiredLiteral {
	literal, ok := newRequiredLiteral(node.Rune, node.Flags&syntax.FoldCase != 0)
	if !ok {
		return nil
	}

	return []requiredLiteral{literal}
}

// longestBranchLiterals returns the literals of the concatenation branch holding the longest one.
func longestBranchLiterals(branches []*syntax.Regexp) []requiredLiteral {
	var longest []requiredLiteral
	for _, branch := range branches {
		if literals := requiredLiterals(branch); longestLiteral(literals) > longestLiteral(longest) {
			longest = literals
		}
	}

	return longest
}

// alternativeLiterals returns every branch's literals, or none when a branch can match without any.
func alternativeLiterals(branches []*syntax.Regexp) []requiredLiteral {
	var all []requiredLiteral
	for _, branch := range branches {
		literals := requiredLiterals(branch)
		if len(literals) == 0 {
			return nil
		}
		all = append(all, literals...)
	}

	return all
}

// repeatedLiterals returns the literals of a repetition that runs at least once.
func repeatedLiterals(node *syntax.Regexp) []requiredLiteral {
	if node.Op == syntax.OpRepeat && node.Min == 0 {
		return nil
	}

	return requiredLiterals(node.Sub[0])
}

// newRequiredLiteral reports ok false when the literal cannot be looked up as plain text:
// U+FFFD also matches any invalid byte, and foldCopy only lowers ASCII letters.
func newRequiredLiteral(runes []rune, fold bool) (requiredLiteral, bool) {
	text := make([]rune, 0, len(runes))
	for _, r := range runes {
		if r == utf8.RuneError || (fold && r >= utf8.RuneSelf) {
			return requiredLiteral{}, false
		}
		if fold {
			r = unicode.ToLower(r)
		}
		text = append(text, r)
	}

	return requiredLiteral{text: string(text), fold: fold}, true
}

func longestLiteral(literals []requiredLiteral) int {
	longest := 0
	for _, literal := range literals {
		longest = max(longest, len(literal.text))
	}

	return longest
}

// foldCopy lowers the ASCII letters of content, and the runes that fold to an ASCII letter,
// so that a case-insensitive literal is a plain substring of the copy.
func foldCopy(content string) string {
	var builder strings.Builder
	builder.Grow(len(content))
	for i := 0; i < len(content); i++ {
		c := content[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		builder.WriteByte(c)
	}
	folded := builder.String()
	for _, fold := range exoticFolds {
		folded = strings.ReplaceAll(folded, fold[0], fold[1])
	}

	return folded
}
