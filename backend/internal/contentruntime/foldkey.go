package contentruntime

import (
	"strings"
	"unicode"
)

// accentBase maps the accented letters used in Portuguese (and common Latin
// loanwords such as Ágape) to their base letter. Characters outside the table
// keep their lowercase form, so ordering stays deterministic.
var accentBase = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y',
}

// foldKey returns a sort key that ignores letter case and Portuguese accents.
func foldKey(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		if base, ok := accentBase[r]; ok {
			r = base
		}
		b.WriteRune(r)
	}
	return b.String()
}

// lessFolded orders by folded text, then by id to break ties.
func lessFolded(aText, aID, bText, bID string) bool {
	ka, kb := foldKey(aText), foldKey(bText)
	if ka != kb {
		return ka < kb
	}
	return aID < bID
}
