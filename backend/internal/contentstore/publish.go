package contentstore

import (
	"context"
	"io/fs"
	"path"
	"strings"
)

// Tipos de documento do pacote, como ItemType os devolve.
const (
	TypeCatalog           = "catalog"
	TypeLesson            = "lesson"
	TypeQuiz              = "quiz"
	TypeGlossary          = "glossary"
	TypeTimeline          = "timeline"
	TypeLibrary           = "library"
	TypePrayer            = "prayer"
	TypeSaint             = "saint"
	TypeDevotion          = "devotion"
	TypeVirtue            = "virtue"
	TypeSin               = "sin"
	TypeLibraryCategories = "library_categories"
)

// ItemType diz o tipo do documento pelo caminho ("" se não é do pacote).
func ItemType(p string) string {
	if !IsPackagePath(p) {
		return ""
	}
	switch dir := path.Dir(p); {
	case p == "catalog.yaml":
		return TypeCatalog
	case p == "library/categorias.yaml":
		return TypeLibraryCategories
	case dir == "lessons":
		return TypeLesson
	case dir == "quizzes":
		return TypeQuiz
	case dir == "glossary":
		return TypeGlossary
	case dir == "timeline":
		return TypeTimeline
	case dir == "prayers":
		return TypePrayer
	case dir == "saints":
		return TypeSaint
	case dir == "sins":
		return TypeSin
	case dir == "devotions":
		return TypeDevotion
	case dir == "virtues":
		return TypeVirtue
	case dir == "library" || strings.HasPrefix(dir, "library/"):
		return TypeLibrary
	}
	return ""
}

// PublishedFS é o pacote publicado como esta transação o enxerga: depois de
// Publish ou Unpublish ele já traz a mudança, de modo que validá-lo antes do
// commit é validar o pacote candidato. Se a validação falhar, o chamador
// devolve erro de WithTx e nada vai para o banco nem para o público.
func (t *Tx) PublishedFS(ctx context.Context) (fs.FS, error) {
	return publishedFS(ctx, t.q)
}
