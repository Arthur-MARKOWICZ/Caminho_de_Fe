package contentruntime

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Pacote real do MVP (issue 09): estes testes leem o content/ do repositório,
// não o fixture de testdata/. O conteúdo editorial é checado pelo fluxo de
// revisão; aqui só a estrutura, a cobertura e o status editorial.

var (
	mvpTrailIDs        = []string{"introducao", "historia", "sacramentos"}
	mvpSacramentLesson = []string{
		"batismo", "confirmacao", "eucaristia", "penitencia-e-reconciliacao",
		"uncao-dos-enfermos", "ordem", "matrimonio",
	}
	mvpSaintIDs           = []string{"nossa-senhora", "sao-jose", "sao-francisco-de-assis", "santo-antonio", "santa-teresinha", "santo-agostinho", "sao-tomas-de-aquino", "santa-teresa-d-avila", "sao-joao-paulo-ii", "santa-rita", "sao-bento", "santa-clara"}
	mvpGiftIDs            = []string{"dom-sabedoria", "dom-entendimento", "dom-conselho", "dom-fortaleza", "dom-ciencia", "dom-piedade", "dom-temor-de-deus"}
	mvpFruitIDs           = []string{"fruto-caridade", "fruto-alegria", "fruto-paz", "fruto-paciencia", "fruto-bondade", "fruto-longanimidade", "fruto-benignidade", "fruto-mansidao", "fruto-fidelidade", "fruto-modestia", "fruto-continencia", "fruto-castidade"}
	mvpPrayerIDs          = []string{"pai-nosso", "ave-maria", "gloria", "credo", "salve-rainha", "ato-de-contricao", "anjo-da-guarda", "sinal-da-cruz"}
	primaryReferenceKinds = map[string]bool{"catecismo": true, "biblia": true, "concilio": true, "magisterio": true}
)

const (
	mvpMinLessons        = 30
	mvpMaxLessons        = 50
	mvpMinQuestions      = 90
	mvpMinQuizQuestions  = 2
	mvpSymbolsCategory   = "simbolos"
	mvpMinSymbols        = 6
	mvpMinTimelineEvents = 15
)

// checkMVPPackage returns one problem per violation, each naming the item.
func checkMVPPackage(pkg *Package) []string {
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, fmt.Sprintf(format, args...))
	}

	trails := map[string]Trail{}
	lessonIDs := map[string]bool{}
	for _, t := range pkg.catalog.Trails {
		trails[t.ID] = t
		for _, c := range t.Courses {
			for _, m := range c.Modules {
				for _, l := range m.Lessons {
					lessonIDs[l.ID] = true
				}
			}
		}
	}
	for _, id := range mvpTrailIDs {
		if _, ok := trails[id]; !ok {
			add("trilha %q ausente do catálogo", id)
		}
	}
	if n := len(lessonIDs); n < mvpMinLessons || n > mvpMaxLessons {
		add("catálogo tem %d lições únicas, esperado entre %d e %d", n, mvpMinLessons, mvpMaxLessons)
	}

	if sac, ok := trails["sacramentos"]; ok {
		inTrail := map[string]bool{}
		for _, c := range sac.Courses {
			for _, m := range c.Modules {
				for _, l := range m.Lessons {
					inTrail[l.ID] = true
				}
			}
		}
		for _, id := range mvpSacramentLesson {
			if !inTrail[id] {
				add("trilha sacramentos sem a lição %q", id)
			}
		}
	}

	questions := 0
	for id := range lessonIDs {
		lesson, ok := pkg.lessons[id]
		if !ok {
			continue
		}
		if lesson.QuizID == "" {
			add("lição %q sem quiz", id)
			continue
		}
		if q := len(pkg.quizzes[lesson.QuizID].Questions); q < mvpMinQuizQuestions {
			add("quiz %q tem %d pergunta(s), esperado ao menos %d", lesson.QuizID, q, mvpMinQuizQuestions)
		}
	}
	for _, quiz := range pkg.quizzes {
		questions += len(quiz.Questions)
	}
	if questions < mvpMinQuestions {
		add("pacote tem %d perguntas, esperado ao menos %d", questions, mvpMinQuestions)
	}

	symbols := 0
	for _, e := range pkg.library.entries {
		if e.CategoryID == mvpSymbolsCategory {
			symbols++
		}
	}
	if symbols < mvpMinSymbols {
		add("categoria %q tem %d entradas, esperado ao menos %d", mvpSymbolsCategory, symbols, mvpMinSymbols)
	}
	if n := len(pkg.timeline.events); n < mvpMinTimelineEvents {
		add("linha do tempo tem %d eventos, esperado ao menos %d", n, mvpMinTimelineEvents)
	}

	for _, id := range mvpPrayerIDs {
		if _, ok := pkg.prayers.byID[id]; !ok {
			add("oração %q ausente do pacote", id)
		}
	}

	for _, id := range mvpSaintIDs {
		if _, ok := pkg.saints.byID[id]; !ok {
			add("santo %q ausente do pacote", id)
		}
	}
	if n := len(pkg.saints.list); n != len(mvpSaintIDs) {
		add("pacote tem %d santos, esperado exatamente %d", n, len(mvpSaintIDs))
	}

	problems = append(problems, checkGiftsAndFruits(pkg)...)
	problems = append(problems, checkRosary(pkg)...)
	problems = append(problems, checkVirtues(pkg)...)
	problems = append(problems, checkPublished(pkg)...)
	return problems
}

// checkGiftsAndFruits reports what is missing from the categories "dons" and
// "frutos". Publication and editor are checked by checkPublished.
func checkGiftsAndFruits(pkg *Package) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	entries := map[string]LibraryEntry{}
	count := map[string]int{}
	for _, e := range pkg.library.entries {
		entries[e.ID] = e
		count[e.CategoryID]++
	}
	hasRelated := func(list []Related, kind, id string) bool {
		return slices.ContainsFunc(list, func(r Related) bool { return r.Kind == kind && r.ID == id })
	}
	// require returns the entry after the checks common to gifts and fruits.
	require := func(id, category string) (LibraryEntry, bool) {
		e, ok := entries[id]
		if !ok {
			add("entrada %q ausente do pacote", id)
			return e, false
		}
		if e.CategoryID != category {
			add("entrada %q está na categoria %q, esperado %q", id, e.CategoryID, category)
		}
		if len(e.Editorial.References) == 0 {
			add("entrada %q sem referências", id)
		}
		return e, true
	}
	requireText := func(e LibraryEntry, text string) {
		if !strings.Contains(e.BodyMarkdown, text) {
			add("entrada %q sem %q no texto", e.ID, text)
		}
	}
	requireKind := func(e LibraryEntry, kind string) {
		if !slices.ContainsFunc(e.Editorial.References, func(r Reference) bool { return r.Kind == kind }) {
			add("entrada %q sem referência do tipo %q", e.ID, kind)
		}
	}

	for _, id := range mvpGiftIDs {
		e, ok := require(id, "dons")
		if !ok {
			continue
		}
		requireKind(e, "biblia")
		requireKind(e, "catecismo")
		requireText(e, "## Na Bíblia e no Catecismo")
		requireText(e, "## Sugestões para o dia a dia")
		requireText(e, "## Sugestão de oração")
		if !hasRelated(e.Related, KindGlossary, "crisma") {
			add("entrada %q sem relacionado glossary:crisma", id)
		}
	}
	for _, id := range mvpFruitIDs {
		if e, ok := require(id, "frutos"); ok {
			requireText(e, "## Sugest")
		}
	}
	if e, ok := require("dons-e-virtudes", "dons"); ok {
		requireKind(e, "catecismo")
		requireText(e, "virtude")
		requireText(e, "§1803")
	}
	for category, want := range map[string]int{"dons": len(mvpGiftIDs) + 1, "frutos": len(mvpFruitIDs)} {
		if n := count[category]; n != want {
			add("categoria %q tem %d entradas, esperado %d", category, n, want)
		}
	}
	if l, ok := pkg.lessons["confirmacao"]; !ok || !hasRelated(l.Related, KindLibrary, "dons-e-virtudes") {
		add(`lição "confirmacao" sem relacionado library:dons-e-virtudes`)
	}
	return problems
}

// mvpRosaryGroups maps each group of the Rosary to its weekdays.
var mvpRosaryGroups = map[string][]int{
	"gozosos": {1, 6}, "luminosos": {4}, "dolorosos": {2, 5}, "gloriosos": {0, 3},
}

// checkRosary reports what is missing from the devotion "terco".
func checkRosary(pkg *Package) []string {
	d, ok := pkg.devotions.byID["terco"]
	if !ok {
		return []string{`devoção "terco" ausente do pacote`}
	}
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	got := map[string]MysteryGroup{}
	for _, g := range d.Groups {
		got[g.ID] = g
	}
	for id, days := range mvpRosaryGroups {
		g, ok := got[id]
		if !ok {
			add("devoção terco sem o grupo %q", id)
			continue
		}
		if gotDays := slices.Sorted(slices.Values(g.Weekdays)); !slices.Equal(gotDays, days) {
			add("grupo %q do terco tem os dias %v, esperado %v", id, gotDays, days)
		}
		if len(g.Mysteries) != 5 {
			add("grupo %q do terco tem %d mistérios, esperado 5", id, len(g.Mysteries))
		}
		for _, m := range g.Mysteries {
			if strings.TrimSpace(m.Reference) == "" {
				add("mistério %q do grupo %q sem referência bíblica", m.Title, id)
			}
		}
	}
	if len(d.Editorial.References) == 0 {
		add("devoção terco sem referências")
	}
	return problems
}

// checkPublished reports every item that is not published, every doctrinal
// item without a primary reference, and every item without a named editor.
// Editor is required for the repository package check only; parseEditorial
// still treats it as optional for derived published status.
func checkPublished(pkg *Package) []string {
	var problems []string
	check := func(kind, id string, ed Editorial) {
		if ed.Status != EditorialPublished {
			problems = append(problems, fmt.Sprintf("%s %q está %s", kind, id, ed.Status))
		}
		if strings.TrimSpace(ed.Editor) == "" {
			problems = append(problems, fmt.Sprintf("%s %q sem responsavelEditorial", kind, id))
		}
		if ed.Nature == NatureDoctrinal && !hasPrimaryReference(ed) {
			problems = append(problems, fmt.Sprintf("%s %q é doutrinaria sem referência primária", kind, id))
		}
	}
	for id, l := range pkg.lessons {
		check("lição", id, l.Editorial)
	}
	for id, q := range pkg.quizzes {
		check("quiz", id, q.Editorial)
	}
	for _, e := range pkg.library.entries {
		check("entrada da biblioteca", e.ID, e.Editorial)
	}
	for _, g := range pkg.glossary {
		check("termo do glossário", g.ID, g.Editorial)
	}
	for _, ev := range pkg.timeline.events {
		check("evento", ev.ID, ev.Editorial)
	}
	for _, p := range pkg.prayers.list {
		check("oração", p.ID, p.Editorial)
	}
	for _, s := range pkg.saints.list {
		check("santo", s.ID, s.Editorial)
	}
	for _, d := range pkg.devotions.list {
		check("devoção", d.ID, d.Editorial)
	}
	for _, v := range pkg.virtues.list {
		check("virtude", v.ID, v.Editorial)
	}
	return problems
}

func hasPrimaryReference(ed Editorial) bool {
	for _, r := range ed.References {
		if primaryReferenceKinds[r.Kind] {
			return true
		}
	}
	return false
}

func TestRepositoryPackageMeetsMVPScope(t *testing.T) {
	pkg := mustBuildPackage(t, repositoryContentDir(t))
	for _, p := range checkMVPPackage(pkg) {
		t.Error(p)
	}
}

func TestRepositoryPackageFullLoop(t *testing.T) {
	rt := mustLoad(t, repositoryContentDir(t))
	ctx := context.Background()

	cat, err := rt.GetCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var trail Trail
	for _, tr := range cat.Trails {
		if tr.ID == "sacramentos" {
			trail = tr
		}
	}
	if trail.ID == "" {
		t.Fatal("trilha sacramentos ausente")
	}
	lessonID := trail.Courses[0].Modules[0].Lessons[0].ID
	lesson, err := rt.GetLesson(lessonID)
	if err != nil {
		t.Fatal(err)
	}
	quiz := rt.content().quizzes[lesson.QuizID]
	answers := make([]Answer, 0, len(quiz.Questions))
	for _, q := range quiz.Questions {
		answers = append(answers, Answer{QuestionID: q.ID, OptionID: q.Answer})
	}
	result, err := rt.SubmitQuizAttempt(ctx, testLearner(t, rt), quiz.ID, answers)
	if err != nil {
		t.Fatal(err)
	}
	if !result.Passed {
		t.Fatalf("tentativa com todas as respostas certas não passou: %+v", result)
	}

	progress, err := rt.Progress(ctx, testLearner(t, rt))
	if err != nil {
		t.Fatal(err)
	}
	if !containsString(progress.CompletedLessonIDs, lessonID) {
		t.Errorf("lição %q não aparece como concluída", lessonID)
	}
	for _, pt := range progress.Trails {
		if pt.ID == "sacramentos" && pt.Completed != 1 {
			t.Errorf("trilha sacramentos com %d concluídas, want 1", pt.Completed)
		}
	}
}

func TestMVPCheckDetectsMissingTrail(t *testing.T) {
	dir := copyRepositoryContent(t)
	editCatalog(t, dir, func(c *catalogFile) {
		kept := c.Trails[:0]
		for _, tr := range c.Trails {
			if tr.ID != "sacramentos" {
				kept = append(kept, tr)
			}
		}
		c.Trails = kept
	})
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `trilha "sacramentos" ausente`)
}

func TestMVPCheckDetectsLessonWithoutQuiz(t *testing.T) {
	dir := copyRepositoryContent(t)
	lessonID := firstCatalogLesson(t, dir)
	removeQuizFromLesson(t, dir, lessonID)
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `lição "`+lessonID+`" sem quiz`)
}

func TestMVPCheckDetectsDraftAndSecondaryOnlyDoctrine(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "catalog.yaml", "trails: []\n")
	if err := os.MkdirAll(filepath.Join(dir, "lessons"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "glossary/rascunho.md", "---\nid: rascunho\ntermo: Rascunho\nnatureza: interpretativa\n---\nTermo sem referência.\n")
	writeFile(t, dir, "glossary/doutrina.md", `---
id: doutrina
termo: Doutrina
natureza: doutrinaria
responsavelEditorial: Editor
classificacaoTematica: glossario
dataPublicacao: 2026-11-17
dataUltimaRevisao: 2026-11-17
referencias:
  - tipo: outra
    citacao: Obra secundária
---
Termo com fonte só secundária.
`)
	problems := checkPublished(mustBuildPackage(t, dir))
	assertProblem(t, problems, `termo do glossário "rascunho" está draft`)
	assertProblem(t, problems, `termo do glossário "rascunho" sem responsavelEditorial`)
	assertProblem(t, problems, `termo do glossário "doutrina" é doutrinaria sem referência primária`)
	for _, p := range problems {
		if strings.Contains(p, `"doutrina" está`) {
			t.Errorf("termo publicado reportado como draft: %s", p)
		}
	}
}

func TestPublishedCheckDetectsMissingEditor(t *testing.T) {
	dir := copyRepositoryContent(t)
	lessonID := firstCatalogLesson(t, dir)
	clearEditorInFile(t, filepath.Join(dir, "lessons", lessonID+".md"))
	problems := checkPublished(mustBuildPackage(t, dir))
	assertProblem(t, problems, `lição "`+lessonID+`" sem responsavelEditorial`)
}

func TestPublishedCheckDetectsBlankEditor(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "catalog.yaml", "trails: []\n")
	writeFile(t, dir, "glossary/em-branco.md", `---
id: em-branco
termo: Em branco
natureza: historica
responsavelEditorial: "   "
classificacaoTematica: glossario
dataPublicacao: 2026-11-17
dataUltimaRevisao: 2026-11-17
referencias:
  - tipo: catecismo
    citacao: "§1"
---
Termo com editor só whitespace.
`)
	problems := checkPublished(mustBuildPackage(t, dir))
	assertProblem(t, problems, `termo do glossário "em-branco" sem responsavelEditorial`)
	for _, p := range problems {
		if strings.Contains(p, `"em-branco" está`) {
			t.Errorf("termo publicado reportado como draft: %s", p)
		}
	}
}

func TestMVPCheckDetectsMissingGift(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "library", "dons", "dom-conselho.md")); err != nil {
		t.Fatal(err)
	}
	// Sem isto o Build falha no link do resumo antes de chegar ao check.
	overview := filepath.Join(dir, "library", "dons", "dons-e-virtudes.md")
	raw, err := os.ReadFile(overview)
	if err != nil {
		t.Fatal(err)
	}
	raw = []byte(strings.Replace(string(raw), "  - library:dom-conselho\n", "", 1))
	if err := os.WriteFile(overview, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	problems := checkMVPPackage(mustBuildPackage(t, dir))
	assertProblem(t, problems, `entrada "dom-conselho" ausente`)
	for _, p := range problems {
		if strings.Contains(p, "ausente") && !strings.Contains(p, "dom-conselho") {
			t.Errorf("item presente reportado como ausente: %s", p)
		}
	}
}

// ato-de-contricao: the Rosary uses the other prayers, so the package still loads
// once the capital sins, which point to it, are gone.
func TestMVPCheckDetectsMissingPrayer(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "prayers", "ato-de-contricao.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(dir, "sins")); err != nil {
		t.Fatal(err)
	}
	problems := checkMVPPackage(mustBuildPackage(t, dir))
	assertProblem(t, problems, `oração "ato-de-contricao" ausente`)
	for _, p := range problems {
		if strings.Contains(p, "ausente") && !strings.Contains(p, "ato-de-contricao") {
			t.Errorf("oração presente reportada como ausente: %s", p)
		}
	}
}

func TestPublishedCheckDetectsDraftPrayer(t *testing.T) {
	dir := copyRepositoryContent(t)
	rewritePrayerFront(t, filepath.Join(dir, "prayers", "pai-nosso.md"), func(line string) bool { return strings.HasPrefix(line, "referencias:") })
	assertProblem(t, checkPublished(mustBuildPackage(t, dir)), `oração "pai-nosso" está draft`)
}

func TestPublishedCheckDetectsPrayerWithoutEditor(t *testing.T) {
	dir := copyRepositoryContent(t)
	clearEditorInFile(t, filepath.Join(dir, "prayers", "ave-maria.md"))
	assertProblem(t, checkPublished(mustBuildPackage(t, dir)), `oração "ave-maria" sem responsavelEditorial`)
}

func TestFixtureKeepsDrafts(t *testing.T) {
	pkg := mustBuildPackage(t, fixtureContentDir(t))
	if len(checkPublished(pkg)) == 0 {
		t.Fatal("fixture de teste deveria conter drafts")
	}
}

// --- helpers ---

func repositoryContentDir(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", "content"))
}

// mustBuildPackage loads content via Build only (no Postgres). Use for MVP /
// publication checks that inspect the package graph.
func mustBuildPackage(t *testing.T, contentDir string) *Package {
	t.Helper()
	pkg, err := Build(os.DirFS(contentDir))
	if err != nil {
		t.Fatalf("Build(%s): %v", contentDir, err)
	}
	return pkg
}

func copyRepositoryContent(t *testing.T) string {
	t.Helper()
	src := repositoryContentDir(t)
	dst := t.TempDir()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func editCatalog(t *testing.T, dir string, edit func(*catalogFile)) {
	t.Helper()
	path := filepath.Join(dir, "catalog.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var c catalogFile
	if err := yaml.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	edit(&c)
	out, err := yaml.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func firstCatalogLesson(t *testing.T, dir string) string {
	t.Helper()
	var id string
	editCatalog(t, dir, func(c *catalogFile) {
		id = c.Trails[0].Courses[0].Modules[0].Lessons[0]
	})
	return id
}

// removeQuizFromLesson drops the lesson's quiz reference and its quiz file,
// so the package still loads.
func removeQuizFromLesson(t *testing.T, dir, lessonID string) {
	t.Helper()
	path := filepath.Join(dir, "lessons", lessonID+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var quizID string
	var kept []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "quiz:") {
			quizID = strings.TrimSpace(strings.TrimPrefix(line, "quiz:"))
			continue
		}
		kept = append(kept, line)
	}
	if quizID == "" {
		t.Fatalf("lição %q não tem quiz para remover", lessonID)
	}
	if err := os.WriteFile(path, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "quizzes", quizID+".yaml")); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// rewritePrayerFront drops the front matter line that drop matches, plus the
// list items right below it, so the prayer loses that field and still loads.
func rewritePrayerFront(t *testing.T, path string, drop func(line string) bool) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	skipping, dropped := false, false
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case drop(line):
			skipping, dropped = true, true
		case skipping && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "- ")):
		default:
			skipping = false
			kept = append(kept, line)
		}
	}
	if !dropped {
		t.Fatalf("%s não tem a linha esperada", path)
	}
	if err := os.WriteFile(path, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

// clearEditorInFile removes the responsavelEditorial line so the item loads
// without an editor (derived published status may still hold).
func clearEditorInFile(t *testing.T, path string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var kept []string
	removed := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "responsavelEditorial:") {
			removed = true
			continue
		}
		kept = append(kept, line)
	}
	if !removed {
		t.Fatalf("%s não tem responsavelEditorial para remover", path)
	}
	if err := os.WriteFile(path, []byte(strings.Join(kept, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertProblem(t *testing.T, problems []string, want string) {
	t.Helper()
	for _, p := range problems {
		if strings.Contains(p, want) {
			return
		}
	}
	t.Errorf("nenhum problema contém %q; problemas: %v", want, problems)
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func TestMVPCheckDetectsMissingSaint(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "saints", "santa-rita.md")); err != nil {
		t.Fatal(err)
	}
	problems := checkMVPPackage(mustBuildPackage(t, dir))
	assertProblem(t, problems, `santo "santa-rita" ausente`)
	for _, p := range problems {
		if strings.Contains(p, "ausente") && !strings.Contains(p, "santa-rita") {
			t.Errorf("santo presente reportado como ausente: %s", p)
		}
	}
}

func TestPublishedCheckDetectsDraftSaint(t *testing.T) {
	dir := copyRepositoryContent(t)
	rewritePrayerFront(t, filepath.Join(dir, "saints", "sao-bento.md"), func(line string) bool { return strings.HasPrefix(line, "referencias:") })
	assertProblem(t, checkPublished(mustBuildPackage(t, dir)), `santo "sao-bento" está draft`)
}

func TestPublishedCheckDetectsSaintWithoutEditor(t *testing.T) {
	dir := copyRepositoryContent(t)
	clearEditorInFile(t, filepath.Join(dir, "saints", "santo-agostinho.md"))
	assertProblem(t, checkPublished(mustBuildPackage(t, dir)), `santo "santo-agostinho" sem responsavelEditorial`)
}

func TestMVPCheckDetectsRosaryWithoutGroup(t *testing.T) {
	dir := copyRepositoryContent(t)
	file := filepath.Join(dir, "devotions", "terco.md")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	// Rename the group so the Rosary no longer has "luminosos".
	if err := os.WriteFile(file, []byte(strings.Replace(string(raw), "id: luminosos", "id: outro", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `grupo "luminosos"`)
}

func TestMVPCheckDetectsMissingRosary(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "devotions", "terco.md")); err != nil {
		t.Fatal(err)
	}
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `devoção "terco" ausente`)
}

// The guide has one position per prayer repetition or instruction: the opening,
// the decade once per mystery, then the closing. Web and Android flatten the
// same way, so the real Rosary has the same total in every group.
func TestRepositoryRosaryHasSeventyFourGuidePositions(t *testing.T) {
	rt := mustLoad(t, repositoryContentDir(t))
	d, err := rt.GetDevotion("terco")
	if err != nil {
		t.Fatal(err)
	}
	count := func(steps []DevotionStep) (n int) {
		for _, s := range steps {
			if s.Prayer != nil {
				n += s.Times
			} else {
				n++
			}
		}
		return n
	}
	if o, c := count(d.Opening), count(d.Closing); o != 7 || c != 2 || count(d.Decade) != 13 {
		t.Fatalf("opening %d, decade %d, closing %d; want 7, 13, 2", o, count(d.Decade), c)
	}
	for _, g := range d.Groups {
		if total := count(d.Opening) + len(g.Mysteries)*count(d.Decade) + count(d.Closing); total != 74 {
			t.Errorf("group %s has %d positions, want 74", g.ID, total)
		}
	}
}

var mvpVirtueIDs = []string{"prudencia", "justica", "fortaleza", "temperanca", "fe", "esperanca", "caridade"}

// mvpPracticeAreas: each entry is the words one practice area of a virtue must
// contain (lower case).
var mvpPracticeAreas = [][]string{{"família"}, {"trabalho"}, {"amiz"}, {"tempo", "dinheiro"}, {"internet"}}

var lessonLinkRe = regexp.MustCompile(`\]\(/trilhas/([^/)]+)/cursos/([^/)]+)/modulos/([^/)]+)/licoes/([^/)#?]+)`)

// checkVirtues reports what is missing from the seven virtues of the package.
func checkVirtues(pkg *Package) []string {
	var problems []string
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }

	lessonPaths := map[string]bool{}
	for _, t := range pkg.catalog.Trails {
		for _, c := range t.Courses {
			for _, m := range c.Modules {
				for _, l := range m.Lessons {
					lessonPaths[strings.Join([]string{t.ID, c.ID, m.ID, l.ID}, "/")] = true
				}
			}
		}
	}

	var order []string
	for _, v := range pkg.virtues.list {
		order = append(order, v.ID)
	}
	if !slices.Equal(order, mvpVirtueIDs) {
		add("virtudes do pacote são %v, esperado %v", order, mvpVirtueIDs)
	}

	for i, id := range mvpVirtueIDs {
		v, ok := pkg.virtues.byID[id]
		if !ok {
			add("virtude %q ausente do pacote", id)
			continue
		}
		group := "cardeal"
		if i >= 4 {
			group = "teologal"
		}
		if v.Group != group {
			add("virtude %q no grupo %q, esperado %q", id, v.Group, group)
		}
		refs := map[string]bool{}
		for _, r := range v.Editorial.References {
			if r.Kind != "magisterio" || strings.Contains(r.Citation, "CIC") || strings.Contains(r.Citation, "Catecismo") {
				refs[r.Kind] = true
			}
		}
		if !refs["biblia"] {
			add("virtude %q sem referência biblia", id)
		}
		if !refs["magisterio"] {
			add("virtude %q sem referência magisterio ao Catecismo", id)
		}
		for _, words := range mvpPracticeAreas {
			if !slices.ContainsFunc(v.Practices, func(p VirtuePractice) bool {
				area := strings.ToLower(p.Area)
				return !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(area, w) })
			}) {
				add("virtude %q sem prática para %v", id, words)
			}
		}
		for _, kind := range []string{KindSaint, KindPrayer} {
			if !slices.ContainsFunc(v.Related, func(r Related) bool { return r.Kind == kind }) {
				add("virtude %q sem relacionado %s", id, kind)
			}
		}
		sacrament := false
		for _, m := range lessonLinkRe.FindAllStringSubmatch(v.BodyMarkdown, -1) {
			path := strings.Join(m[1:], "/")
			if !lessonPaths[path] {
				add("virtude %q liga para lição inexistente %q", id, path)
			} else if m[1] == "sacramentos" {
				sacrament = true
			}
		}
		if !sacrament {
			add("virtude %q sem link para lição de sacramento", id)
		}
	}
	return problems
}

func TestMVPCheckDetectsMissingVirtue(t *testing.T) {
	dir := copyRepositoryContent(t)
	if err := os.Remove(filepath.Join(dir, "virtues", "temperanca.md")); err != nil {
		t.Fatal(err)
	}
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `virtude "temperanca" ausente`)
}

func TestPublishedCheckDetectsDraftVirtue(t *testing.T) {
	dir := copyRepositoryContent(t)
	rewritePrayerFront(t, filepath.Join(dir, "virtues", "justica.md"), func(line string) bool { return strings.HasPrefix(line, "referencias:") })
	assertProblem(t, checkPublished(mustBuildPackage(t, dir)), `virtude "justica" está draft`)
}

func TestMVPCheckDetectsBrokenVirtueLessonLink(t *testing.T) {
	dir := copyRepositoryContent(t)
	file := filepath.Join(dir, "virtues", "fe.md")
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	broken := strings.Replace(string(raw), "/licoes/", "/licoes/nao-existe-", 1)
	if err := os.WriteFile(file, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	assertProblem(t, checkMVPPackage(mustBuildPackage(t, dir)), `virtude "fe" liga para lição inexistente`)
}
