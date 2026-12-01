package contentstore

import "strings"

// DiffOp marca o que aconteceu com uma linha entre duas versões.
type DiffOp string

const (
	DiffSame    DiffOp = "same"
	DiffAdded   DiffOp = "added"
	DiffRemoved DiffOp = "removed"
)

// DiffLine é uma linha do diff, na ordem do texto.
type DiffLine struct {
	Op   DiffOp
	Text string
}

// Comparison é o resultado de Store.Compare.
type Comparison struct {
	From, To Version
	Lines    []DiffLine
}

// Changed diz se as versões diferem.
func (c Comparison) Changed() bool {
	for _, l := range c.Lines {
		if l.Op != DiffSame {
			return true
		}
	}
	return false
}

// diffLines compara dois textos linha a linha (subsequência comum mais longa).
func diffLines(from, to string) []DiffLine {
	a, b := splitLines(from), splitLines(to)
	lcs := make([][]int, len(a)+1)
	for i := range lcs {
		lcs[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out []DiffLine
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			out = append(out, DiffLine{DiffSame, a[i]})
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			out = append(out, DiffLine{DiffRemoved, a[i]})
			i++
		default:
			out = append(out, DiffLine{DiffAdded, b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		out = append(out, DiffLine{DiffRemoved, a[i]})
	}
	for ; j < len(b); j++ {
		out = append(out, DiffLine{DiffAdded, b[j]})
	}
	return out
}

func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
