package contentruntime

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The seven capital sins in the traditional order (CIC §1866).
var mvpSinIDs = []string{"soberba", "avareza", "inveja", "ira", "luxuria", "gula", "preguica"}

const penanceLessonID = "penitencia-e-reconciliacao"

// checkSins reports each missing or non-conforming capital sin of the repository package.
func checkSins(pkg *Package) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	link := "](" + pkg.lessonPaths[penanceLessonID] + ")"
	for _, id := range mvpSinIDs {
		s, ok := pkg.sins.byID[id]
		if !ok {
			add("pecado %q ausente do pacote", id)
			continue
		}
		ed := s.Editorial
		if ed.Status != EditorialPublished || strings.TrimSpace(ed.Editor) == "" || ed.Nature != NatureDoctrinal {
			add("pecado %q precisa estar publicado, doutrinaria e com responsavelEditorial", id)
		}
		if !slices.ContainsFunc(ed.References, func(r Reference) bool { return r.Kind == "catecismo" }) {
			add("pecado %q sem referência ao Catecismo", id)
		}
		if !slices.ContainsFunc(s.Related, func(r Related) bool { return r.Kind == KindPrayer && r.ID == "ato-de-contricao" }) {
			add("pecado %q sem prayer:ato-de-contricao", id)
		}
		if !strings.Contains(s.BodyMarkdown, link) {
			add("pecado %q sem o link da lição de Penitência", id)
		}
	}
	return problems
}

func TestRepositoryPackageHasTheSevenCapitalSins(t *testing.T) {
	pkg := mustBuildPackage(t, repositoryContentDir(t))
	for _, p := range checkSins(pkg) {
		t.Error(p)
	}
	var got []string
	for _, s := range pkg.sins.list {
		got = append(got, s.ID)
	}
	if !slices.Equal(got, mvpSinIDs) {
		t.Errorf("sins = %v, want %v", got, mvpSinIDs)
	}
}

func TestSinCheckDetectsMissingSin(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "sins", "gula.md")); err != nil {
		t.Fatal(err)
	}
	assertProblem(t, checkSins(mustBuildPackage(t, dir)), `pecado "gula" ausente`)
}
