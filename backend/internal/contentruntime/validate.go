package contentruntime

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing/fstest"

	"gopkg.in/yaml.v3"
)

// Issue é um problema de conteúdo em forma estruturada, para quem escreve
// (pessoa ou agente) corrigir o item sozinho.
type Issue struct {
	Path    string // documento do pacote; "" quando o problema é do pacote todo
	Field   string // campo do arquivo (ex.: "referencias", "natureza", "quiz"); "" se não há um só
	Code    string // código estável (ex.: "reference_required", "duplicate_id")
	Message string // explicação em português
}

// Códigos estáveis dos problemas de conteúdo.
const (
	CodeRequired           = "required"
	CodeDuplicateID        = "duplicate_id"
	CodeBrokenReference    = "broken_reference"
	CodeOrphanQuiz         = "quiz_without_lesson"
	CodeSharedQuiz         = "quiz_shared"
	CodeIDMismatch         = "id_mismatch"
	CodeInvalidFrontmatter = "invalid_frontmatter"
	CodeInvalidYAML        = "invalid_yaml"
	CodeInvalidEditorial   = "invalid_editorial"
	CodeInvalidContent     = "invalid_content"
	CodeReferenceRequired  = "reference_required"
	CodeThemeRequired      = "theme_required"
	CodeDateRequired       = "date_required"
	CodeInvalidRelated     = "invalid_related"
)

// ValidatePackage valida o pacote inteiro em fsys com as mesmas regras do
// boot (Build): ids únicos, referências cruzadas, quiz ligado à lição, formato
// de cada documento e metadados editoriais bem formados. Devolve nil se o
// pacote é válido. O Build para no primeiro erro, então há no máximo um
// problema por chamada.
func ValidatePackage(fsys fs.FS) []Issue {
	if _, err := Build(fsys); err != nil {
		return []Issue{issueFromError("", err)}
	}
	return nil
}

// ValidateDocument valida um documento sozinho (formato, campos obrigatórios,
// metadados editoriais bem formados), sem olhar para o resto do pacote.
// Serve para dar erro por campo ao enviar um rascunho para revisão.
func ValidateDocument(docPath string, raw []byte) []Issue {
	if _, _, err := parseDocument(docPath, raw); err != nil {
		return []Issue{issueFromError(docPath, err)}
	}
	return nil
}

// PublishCriteria aplica os critérios editoriais de publicação ao documento:
// classificação temática, datas de publicação e de última revisão e ao menos
// uma referência. Documentos sem metadados editoriais (catálogo, categorias)
// não têm critérios. Documento que não passa em ValidateDocument devolve nil
// aqui (o problema dele já vem de lá).
func PublishCriteria(docPath string, raw []byte) []Issue {
	ed, has, err := parseDocument(docPath, raw)
	if err != nil || !has || ed.Status == EditorialPublished {
		return nil
	}
	var out []Issue
	if len(ed.References) == 0 {
		out = append(out, Issue{Path: docPath, Field: "referencias", Code: CodeReferenceRequired,
			Message: "Inclua ao menos uma referência (tipo, citacao e, se houver, url) de fonte aprovada: Catecismo, Bíblia, Concílio ou Magistério."})
	}
	if ed.Theme == "" {
		out = append(out, Issue{Path: docPath, Field: "classificacaoTematica", Code: CodeThemeRequired,
			Message: "Informe a classificação temática (classificacaoTematica) para publicar."})
	}
	if ed.PublishedOn == "" {
		out = append(out, Issue{Path: docPath, Field: "dataPublicacao", Code: CodeDateRequired,
			Message: "Informe a data de publicação (dataPublicacao, AAAA-MM-DD) para publicar."})
	}
	if ed.LastReviewedOn == "" {
		out = append(out, Issue{Path: docPath, Field: "dataUltimaRevisao", Code: CodeDateRequired,
			Message: "Informe a data da última revisão (dataUltimaRevisao, AAAA-MM-DD) para publicar."})
	}
	return out
}

// ValidatePublish valida o pacote candidato em fsys (o conteúdo publicado já
// com a versão que será publicada no lugar da anterior) e os critérios
// editoriais do documento docPath. Devolve nil se pode publicar.
func ValidatePublish(fsys fs.FS, docPath string) []Issue {
	out := ValidatePackage(fsys)
	if raw, err := fs.ReadFile(fsys, docPath); err == nil {
		out = append(out, PublishCriteria(docPath, raw)...)
	}
	return out
}

// parseDocument lê um documento do pacote sozinho. has diz se o tipo de
// documento carrega metadados editoriais.
func parseDocument(docPath string, raw []byte) (ed Editorial, has bool, err error) {
	fsys := fstest.MapFS{docPath: {Data: raw}}
	dir := path.Dir(docPath)
	switch {
	case docPath == "catalog.yaml":
		var file catalogFile
		return Editorial{}, false, yaml.Unmarshal(raw, &file)
	case docPath == "library/categorias.yaml":
		_, err := loadLibraryCategories(fsys, docPath, false)
		return Editorial{}, false, err
	case dir == "lessons":
		l, err := parseLessonFile(fsys, docPath)
		return l.Editorial, true, err
	case dir == "quizzes":
		q, err := parseQuizFile(fsys, docPath)
		return q.Editorial, true, err
	case dir == "glossary":
		g, err := parseGlossaryFile(fsys, docPath)
		return g.Editorial, true, err
	case dir == "timeline":
		e, err := parseTimelineFile(fsys, docPath)
		return e.Editorial, true, err
	case dir == "saints":
		s, err := parseSaintFile(fsys, docPath)
		return s.Editorial, true, err
	case dir == "virtues":
		v, err := parseVirtueFile(fsys, docPath)
		return v.Editorial, true, err
	case dir == "sins":
		s, err := parseSinFile(fsys, docPath)
		return s.Editorial, true, err
	case dir == "devotions":
		d, err := parseDevotionFile(fsys, docPath)
		return d.Editorial, true, err
	case dir == "prayers":
		p, err := parsePrayerFile(fsys, docPath)
		return p.Editorial, true, err
	case dir == "library" || strings.HasPrefix(dir, "library/"):
		e, err := parseLibraryFile(fsys, docPath)
		return e.Editorial, true, err
	}
	return Editorial{}, false, fmt.Errorf("%s is not a content package document", docPath)
}

var (
	packagePathRe = regexp.MustCompile(`(?:(?:lessons|quizzes|glossary|timeline|library|prayers|saints|devotions|virtues|sins)/[\w./-]+\.(?:md|yaml)|catalog\.yaml)`)
	sentinelRe    = regexp.MustCompile(`^(?:invalid (?:quiz|catalog|library|glossary|timeline|prayer|saint|devotion|virtue|sin|editorial metadata): )+`)
	frontFieldRe  = regexp.MustCompile(`frontmatter (\w+)`)
	refFieldRe    = regexp.MustCompile(`referencias\[(\d+)\](?:: (tipo|citacao|url))?`)
	questionRe    = regexp.MustCompile(`question (\d+) `)
	editorialRe   = regexp.MustCompile(`\b(natureza|classificacaoTematica|dataPublicacao|dataUltimaRevisao)\b`)
)

// issueFromError traduz o erro de um carregador em Issue: o texto dos erros do
// runtime é estável o bastante para extrair campo e código sem mudar os
// carregadores.
func issueFromError(docPath string, err error) Issue {
	msg := err.Error()
	detail := sentinelRe.ReplaceAllString(msg, "")
	issue := Issue{Path: docPath, Field: fieldOf(msg), Code: codeOf(err, msg)}
	if issue.Path == "" {
		issue.Path = packagePathRe.FindString(msg)
	}
	issue.Message = explain(issue.Code) + " Detalhe: " + detail
	return issue
}

func fieldOf(msg string) string {
	if strings.Contains(msg, "relacionados") {
		return "relacionados"
	}
	if m := refFieldRe.FindStringSubmatch(msg); m != nil {
		if m[2] != "" {
			return fmt.Sprintf("referencias[%s].%s", m[1], m[2])
		}
		return fmt.Sprintf("referencias[%s]", m[1])
	}
	if m := frontFieldRe.FindStringSubmatch(msg); m != nil {
		return m[1]
	}
	if m := editorialRe.FindStringSubmatch(msg); m != nil {
		return m[1]
	}
	if m := questionRe.FindStringSubmatch(msg); m != nil {
		var n int
		_, _ = fmt.Sscanf(m[1], "%d", &n)
		return fmt.Sprintf("questions[%d]", n-1)
	}
	switch {
	case strings.Contains(msg, "references missing quiz"), strings.Contains(msg, "referenced by lessons"):
		return "quiz"
	case strings.Contains(msg, "unknown category"):
		return "categoria"
	case strings.Contains(msg, "not in package"):
		return "lessons"
	case strings.Contains(msg, "repeated"), strings.Contains(msg, "differs from id"), strings.Contains(msg, "not referenced by any lesson"), strings.Contains(msg, "quiz id is empty"):
		return "id"
	case strings.Contains(msg, "body is empty"):
		return "body"
	case strings.Contains(msg, "YAML frontmatter"):
		return "frontmatter"
	case strings.Contains(msg, "no questions"):
		return "questions"
	case strings.Contains(msg, "pass "):
		return "pass"
	}
	return ""
}

func codeOf(err error, msg string) string {
	switch {
	case strings.Contains(msg, "relacionados") && strings.Contains(msg, "not in package"):
		return CodeBrokenReference
	case strings.Contains(msg, "relacionados"):
		return CodeInvalidRelated
	case strings.Contains(msg, "repeated"):
		return CodeDuplicateID
	case strings.Contains(msg, "references missing quiz"), strings.Contains(msg, "not in package"), strings.Contains(msg, "unknown category"):
		return CodeBrokenReference
	case strings.Contains(msg, "not referenced by any lesson"):
		return CodeOrphanQuiz
	case strings.Contains(msg, "referenced by lessons"):
		return CodeSharedQuiz
	case errors.Is(err, ErrInvalidEditorial):
		return CodeInvalidEditorial
	case strings.Contains(msg, "differs from id"):
		return CodeIDMismatch
	case strings.Contains(msg, "YAML frontmatter"):
		return CodeInvalidFrontmatter
	case strings.Contains(msg, "is empty"), strings.Contains(msg, "is required"), strings.Contains(msg, "is missing"), strings.Contains(msg, "no questions"):
		return CodeRequired
	case strings.Contains(msg, "parse"), strings.Contains(msg, "frontmatter:"), strings.Contains(msg, "yaml"):
		return CodeInvalidYAML
	}
	return CodeInvalidContent
}

func explain(code string) string {
	switch code {
	case CodeRequired:
		return "Campo obrigatório ausente ou vazio."
	case CodeDuplicateID:
		return "O id já é usado por outro documento; ids precisam ser únicos."
	case CodeBrokenReference:
		return "A referência aponta para algo que não está publicado no pacote; publique o item referenciado antes ou corrija o id."
	case CodeOrphanQuiz:
		return "O quiz não está ligado a nenhuma lição; a lição deve citá-lo no campo quiz."
	case CodeSharedQuiz:
		return "O quiz é citado por mais de uma lição; cada quiz pertence a uma só lição."
	case CodeIDMismatch:
		return "O nome do arquivo precisa ser igual ao id do documento."
	case CodeInvalidFrontmatter:
		return "O documento precisa começar com um bloco YAML entre linhas '---'."
	case CodeInvalidYAML:
		return "O YAML do documento não pôde ser lido."
	case CodeInvalidRelated:
		return "Cada item de relacionados deve ser tipo:id, com tipo glossary, library, timeline, prayer ou saint, sem repetição."
	case CodeInvalidEditorial:
		return "Os metadados editoriais estão fora das regras (natureza, referências ou datas)."
	}
	return "O conteúdo não segue as regras do pacote."
}
