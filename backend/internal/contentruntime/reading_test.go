package contentruntime

import (
	"strings"
	"testing"
)

func TestCountWordsIgnoresMarkdownSyntax(t *testing.T) {
	tests := []struct {
		name string
		body string
		want int
	}{
		{"plain text", "Um texto simples com seis palavras.", 6},
		{"empty", "", 0},
		{"headings", "# Título\n\n## Outro título\n\nTexto.", 4},
		{"lists", "- item um\n* item dois\n1. item três\n2) item quatro", 8},
		{"emphasis and rules", "**negrito** e *itálico*\n\n---\n\n> citação curta", 5},
		{"links reduced to text", "Leia [o Catecismo](https://www.vatican.va/x) e ![a imagem](img.png).", 6},
		{"autolinks and tags dropped", "Veja <https://example.org> agora<br>.", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := countWords(tt.body); got != tt.want {
				t.Errorf("countWords(%q) = %d, want %d", tt.body, got, tt.want)
			}
		})
	}
}

func TestReadingMinutesRoundsUpWithMinimumOne(t *testing.T) {
	tests := []struct {
		name  string
		words int
		want  int
	}{
		{"empty body", 0, 1},
		{"one word", 1, 1},
		{"exactly 200", 200, 1},
		{"201 words", 201, 2},
		{"400 words", 400, 2},
		{"401 words", 401, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.Repeat("palavra ", tt.words)
			if got := readingMinutes(body); got != tt.want {
				t.Errorf("readingMinutes(%d words) = %d, want %d", tt.words, got, tt.want)
			}
		})
	}
}

func TestReadingMinutesUsesMarkdownBody(t *testing.T) {
	body := "# Título\n\n" + strings.Repeat("- [palavra](https://example.org) **forte**\n", 100) + "fim"
	// 1 heading word + 100 × 2 list words + 1 = 202 words → 2 minutes.
	if got := readingMinutes(body); got != 2 {
		t.Errorf("readingMinutes = %d, want 2", got)
	}
}

func TestLoadComputesReadingMinutesAndHasQuiz(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))
	catalog, err := rt.GetCatalog()
	if err != nil {
		t.Fatal(err)
	}
	lessons := catalog.Trails[0].Courses[0].Modules[0].Lessons
	byID := map[string]CatalogLesson{}
	for _, l := range lessons {
		byID[l.ID] = l
	}
	if l := byID["primeira-licao"]; !l.HasQuiz || l.ReadingMinutes != 1 {
		t.Errorf("primeira-licao = %+v, want HasQuiz true and ReadingMinutes 1", l)
	}
	if l := byID["explorar-o-catalogo"]; l.HasQuiz || l.ReadingMinutes != 1 {
		t.Errorf("explorar-o-catalogo = %+v, want HasQuiz false and ReadingMinutes 1", l)
	}
	lesson, err := rt.GetLesson("primeira-licao")
	if err != nil {
		t.Fatal(err)
	}
	if lesson.ReadingMinutes != 1 {
		t.Errorf("lesson ReadingMinutes = %d, want 1", lesson.ReadingMinutes)
	}
}
