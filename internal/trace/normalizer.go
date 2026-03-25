package trace

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	reURL       = regexp.MustCompile(`https?://\S+`)
	reUUID      = regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	reNumber    = regexp.MustCompile(`\b\d+(\.\d+)?\b`)
	reWhitespace = regexp.MustCompile(`\s+`)
)

// NormalizeText prepares step content for embedding: lowercases, strips URLs,
// UUIDs, and numbers that would bloat the vocabulary without semantic value.
func NormalizeText(s string) string {
	s = strings.ToLower(s)
	s = reURL.ReplaceAllString(s, " __url__ ")
	s = reUUID.ReplaceAllString(s, " __id__ ")
	s = reNumber.ReplaceAllString(s, " __num__ ")
	s = removePunctuation(s)
	s = reWhitespace.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func removePunctuation(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsPunct(r) || unicode.IsSymbol(r) {
			return ' '
		}
		return r
	}, s)
}

// StepText returns a single normalised string representation of a step,
// combining its type, input, output, and content fields.
func StepText(s *Step) string {
	parts := []string{
		string(s.Type),
		s.Content,
		s.Input,
		s.Output,
	}
	combined := strings.Join(parts, " ")
	return NormalizeText(combined)
}

// Tokenize splits normalised text into unigrams.
func Tokenize(text string) []string {
	tokens := strings.Fields(text)
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		if len(t) >= 2 { // skip single-char tokens
			out = append(out, t)
		}
	}
	return out
}
