package extractor

import (
	"regexp"
	"strings"
	"unicode"
)

var (
	reCodeBlock   = regexp.MustCompile("(?s)```.*?```")
	reInlineCode  = regexp.MustCompile("`[^`]+`")
	reHeading     = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	reLink        = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	reImage       = regexp.MustCompile(`!\[[^\]]*\]\([^)]+\)`)
	reHTMLTag     = regexp.MustCompile(`<[^>]+>`)
	rePunctuation = regexp.MustCompile(`[^\w\s]`)
	reSpaces      = regexp.MustCompile(`\s+`)
)

// Normalize strips markdown formatting and returns clean lowercase text.
func Normalize(text string) string {
	text = reCodeBlock.ReplaceAllString(text, " ")
	text = reImage.ReplaceAllString(text, " ")
	text = reLink.ReplaceAllString(text, "$1")
	text = reInlineCode.ReplaceAllString(text, " ")
	text = reHeading.ReplaceAllString(text, " ")
	text = reHTMLTag.ReplaceAllString(text, " ")
	text = rePunctuation.ReplaceAllString(text, " ")
	text = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, text)
	text = reSpaces.ReplaceAllString(text, " ")
	return strings.TrimSpace(text)
}

// Tokenize splits normalized text into tokens, filtering stop words.
func Tokenize(text string) []string {
	words := strings.Fields(text)
	out := make([]string, 0, len(words))
	for _, w := range words {
		if len(w) > 1 && !stopWords[w] {
			out = append(out, w)
		}
	}
	return out
}

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
	"with": true, "by": true, "from": true, "as": true, "is": true, "was": true,
	"are": true, "were": true, "be": true, "been": true, "being": true,
	"have": true, "has": true, "had": true, "do": true, "does": true, "did": true,
	"will": true, "would": true, "could": true, "should": true, "may": true,
	"might": true, "must": true, "can": true, "it": true, "its": true,
	"this": true, "that": true, "these": true, "those": true, "not": true,
	"no": true, "if": true, "so": true, "use": true, "used": true, "using": true,
}
