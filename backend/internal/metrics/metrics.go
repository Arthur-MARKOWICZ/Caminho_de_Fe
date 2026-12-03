// Package metrics calcula os agregados anônimos de uso (aprendizes ativos por
// dia, conclusão por trilha, erro por questão), compartilhados pela CLI
// `server metrics` e pela API admin. Nada aqui devolve id ou e-mail de conta, e
// toda contagem abaixo de MinGroup sai mascarada como "<5".
package metrics

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"caminho-de-fe/backend/internal/db"
)

// MinGroup é o menor grupo exibido: contagens menores saem como "<5" e as
// frações derivadas delas são omitidas. Constante de propósito, sem flag.
const MinGroup = 5

// MaxDays é a maior janela aceita (CLI e API).
const MaxDays = 36500

// Count é uma contagem que se mascara sozinha, no texto e no JSON.
type Count int64

func (c Count) String() string {
	if c < MinGroup {
		return "<5"
	}
	return strconv.FormatInt(int64(c), 10)
}

func (c Count) MarshalJSON() ([]byte, error) {
	if c < MinGroup {
		return []byte(`"<5"`), nil
	}
	return []byte(strconv.FormatInt(int64(c), 10)), nil
}

// trailOf extrai a trilha de um caminho "/trilhas/<trilha>/...".
func trailOf(path string) string {
	seg := strings.Split(path, "/")
	if len(seg) > 2 && seg[1] == "trilhas" {
		return seg[2]
	}
	return ""
}

// LessonTrails liga cada lição do catálogo à sua trilha e conta as lições de cada trilha.
func LessonTrails(paths map[string]string) (trailByLesson map[string]string, totals map[string]int) {
	trailByLesson, totals = map[string]string{}, map[string]int{}
	for lesson, p := range paths {
		if trail := trailOf(p); trail != "" {
			trailByLesson[lesson] = trail
			totals[trail]++
		}
	}
	return trailByLesson, totals
}

type trailStat struct {
	Trail              string
	Started, Completed int64
}

// rate é concluíram/iniciaram; ok é falso sem iniciantes.
func (s trailStat) rate() (float64, bool) {
	if s.Started == 0 {
		return 0, false
	}
	return float64(s.Completed) / float64(s.Started), true
}

// trailStats: iniciou = ≥1 lição da trilha; concluiu = todas as lições dela.
func trailStats(hist []db.TrailCompletionHistogramRow, totals map[string]int) []trailStat {
	byTrail := map[string]*trailStat{}
	var out []trailStat
	for _, h := range hist {
		s := byTrail[h.TrailID]
		if s == nil {
			out = append(out, trailStat{Trail: h.TrailID})
			s = &out[len(out)-1]
			byTrail[h.TrailID] = s
		}
		s.Started += h.Learners
		if h.Done >= int64(totals[h.TrailID]) {
			s.Completed += h.Learners
		}
	}
	return out
}

type Lesson struct {
	Lesson    string `json:"lesson"`
	Completed Count  `json:"completed"`
}

type Trail struct {
	Trail     string   `json:"trail"`
	Started   Count    `json:"started"`
	Completed Count    `json:"completed"`
	Rate      *float64 `json:"rate,omitempty"`
	Lessons   []Lesson `json:"lessons"`
}

type ActiveDay struct {
	Day    string `json:"day"`
	Active Count  `json:"active"`
}

type Question struct {
	Quiz      string   `json:"quiz"`
	Question  string   `json:"question"`
	Answers   Count    `json:"answers"`
	WrongRate *float64 `json:"wrongRate,omitempty"`
}

// shown devolve a fração só quando numerador e denominador passam do limiar.
func shown(num, den int64) *float64 {
	if num < MinGroup || den < MinGroup {
		return nil
	}
	v := float64(num) / float64(den)
	return &v
}

func buildTrails(hist []db.TrailCompletionHistogramRow, lessons []db.LessonCompletionCountsRow, paths map[string]string) []Trail {
	trailByLesson, totals := LessonTrails(paths)
	perTrail := map[string][]Lesson{}
	for _, l := range lessons {
		if t, ok := trailByLesson[l.LessonID]; ok { // lição fora do catálogo: ignorada
			perTrail[t] = append(perTrail[t], Lesson{l.LessonID, Count(l.Learners)})
		}
	}
	out := []Trail{}
	for _, s := range trailStats(hist, totals) {
		ls := perTrail[s.Trail]
		if ls == nil {
			ls = []Lesson{}
		}
		sort.Slice(ls, func(i, j int) bool { return ls[i].Lesson < ls[j].Lesson })
		out = append(out, Trail{Trail: s.Trail, Started: Count(s.Started), Completed: Count(s.Completed),
			Rate: shown(s.Completed, s.Started), Lessons: ls})
	}
	return out
}

func buildQuestions(rows []db.QuizQuestionErrorsRow, limit int) []Question {
	// A ordem usa a fração real, mesmo quando ela não é exibida.
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if l, r := a.Wrong*b.Answers, b.Wrong*a.Answers; l != r {
			return l > r
		}
		if a.Answers != b.Answers {
			return a.Answers > b.Answers
		}
		return a.QuestionID < b.QuestionID
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	out := make([]Question, 0, len(rows))
	for _, r := range rows {
		q := Question{Quiz: r.QuizID, Question: r.QuestionID, Answers: Count(r.Answers)}
		if r.Answers >= MinGroup {
			v := float64(r.Wrong) / float64(r.Answers)
			q.WrongRate = &v
		}
		out = append(out, q)
	}
	return out
}

// Active conta, por dia (UTC, mais recente primeiro), os aprendizes que
// concluíram lição ou enviaram quiz nos últimos days dias, contando hoje. Quem
// apenas lê não aparece. Sem atividade devolve uma lista vazia.
func Active(ctx context.Context, sqlDB *sql.DB, days int) ([]ActiveDay, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	rows, err := db.New(sqlDB).ActiveLearnersPerDay(ctx, today.AddDate(0, 0, 1-days))
	if err != nil {
		return nil, err
	}
	out := make([]ActiveDay, 0, len(rows))
	for _, r := range rows {
		out = append(out, ActiveDay{r.Day.Format("2006-01-02"), Count(r.Learners)})
	}
	return out, nil
}

// Completion devolve, por trilha, quantos iniciaram e concluíram e as conclusões
// por lição. lessonPaths só é chamada quando há conclusões a mapear (a CLI
// carrega o conteúdo sob demanda); devolve lição -> caminho no catálogo.
func Completion(ctx context.Context, sqlDB *sql.DB, lessonPaths func(context.Context) (map[string]string, error)) ([]Trail, error) {
	q := db.New(sqlDB)
	lessons, err := q.LessonCompletionCounts(ctx)
	if err != nil || len(lessons) == 0 {
		return []Trail{}, err
	}
	paths, err := lessonPaths(ctx)
	if err != nil {
		return nil, err
	}
	trailByLesson, _ := LessonTrails(paths)
	mapping := make([]map[string]string, 0, len(trailByLesson))
	for l, t := range trailByLesson {
		mapping = append(mapping, map[string]string{"lesson": l, "trail": t})
	}
	raw, err := json.Marshal(mapping)
	if err != nil {
		return nil, err
	}
	hist, err := q.TrailCompletionHistogram(ctx, string(raw))
	if err != nil {
		return nil, err
	}
	return buildTrails(hist, lessons, paths), nil
}

// Quiz devolve as questões da mais errada para a menos errada, até limit.
func Quiz(ctx context.Context, sqlDB *sql.DB, limit int) ([]Question, error) {
	rows, err := db.New(sqlDB).QuizQuestionErrors(ctx)
	if err != nil {
		return nil, err
	}
	return buildQuestions(rows, limit), nil
}
