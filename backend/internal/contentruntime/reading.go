package contentruntime

import (
	"regexp"
	"strings"
	"unicode"
)

// wordsPerMinute is the reading speed used to estimate lesson reading time.
const wordsPerMinute = 200

var (
	mdImageOrLink   = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	mdAutolinkOrTag = regexp.MustCompile(`<[^>\s]+>`)
	mdLinePrefix    = regexp.MustCompile(`^\s*((#{1,6}|[-*+]|\d+[.)]|>)\s+)+`)
)

// readingMinutes estimates reading time for a Markdown body (without
// frontmatter): words ÷ 200, rounded up, at least 1.
func readingMinutes(bodyMarkdown string) int {
	words := countWords(bodyMarkdown)
	minutes := (words + wordsPerMinute - 1) / wordsPerMinute
	return max(minutes, 1)
}

// countWords counts the words of the text in a Markdown body. Links and
// images are reduced to their text, HTML tags and autolinks are dropped,
// heading, list and quote markers are ignored, and tokens without any letter
// or digit (like "**" or "---") are not words.
func countWords(bodyMarkdown string) int {
	text := mdImageOrLink.ReplaceAllString(bodyMarkdown, "$1")
	text = mdAutolinkOrTag.ReplaceAllString(text, " ")
	count := 0
	for line := range strings.SplitSeq(text, "\n") {
		line = mdLinePrefix.ReplaceAllString(line, "")
		for _, token := range strings.Fields(line) {
			if strings.IndexFunc(token, isWordRune) >= 0 {
				count++
			}
		}
	}
	return count
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
