package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	"caminho-de-fe/backend/internal/contentruntime"
	"caminho-de-fe/backend/internal/contentstore"
	"caminho-de-fe/backend/internal/db"
)

// minGroup é o menor grupo exibido: contagens menores saem como "<5" e as
// frações derivadas delas são omitidas. Constante de propósito, sem flag.
const minGroup = 5

// count é uma contagem que se mascara sozinha, no texto e no JSON.
type count int64

func (c count) String() string {
	if c < minGroup {
		return "<5"
	}
	return strconv.FormatInt(int64(c), 10)
}

func (c count) MarshalJSON() ([]byte, error) {
	if c < minGroup {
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

// lessonTrails liga cada lição do catálogo à sua trilha e conta as lições de cada trilha.
func lessonTrails(paths map[string]string) (trailByLesson map[string]string, totals map[string]int) {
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

type lessonOut struct {
	Lesson    string `json:"lesson"`
	Completed count  `json:"completed"`
}

type trailOut struct {
	Trail     string      `json:"trail"`
	Started   count       `json:"started"`
	Completed count       `json:"completed"`
	Rate      *float64    `json:"rate,omitempty"`
	Lessons   []lessonOut `json:"lessons"`
}

type activeOut struct {
	Day    string `json:"day"`
	Active count  `json:"active"`
}

type questionOut struct {
	Quiz      string   `json:"quiz"`
	Question  string   `json:"question"`
	Answers   count    `json:"answers"`
	WrongRate *float64 `json:"wrongRate,omitempty"`
}

// shown devolve a fração só quando numerador e denominador passam do limiar.
func shown(num, den int64) *float64 {
	if num < minGroup || den < minGroup {
		return nil
	}
	v := float64(num) / float64(den)
	return &v
}

func buildTrails(hist []db.TrailCompletionHistogramRow, lessons []db.LessonCompletionCountsRow, paths map[string]string) []trailOut {
	trailByLesson, totals := lessonTrails(paths)
	perTrail := map[string][]lessonOut{}
	for _, l := range lessons {
		if t, ok := trailByLesson[l.LessonID]; ok { // lição fora do catálogo: ignorada
			perTrail[t] = append(perTrail[t], lessonOut{l.LessonID, count(l.Learners)})
		}
	}
	var out []trailOut
	for _, s := range trailStats(hist, totals) {
		ls := perTrail[s.Trail]
		sort.Slice(ls, func(i, j int) bool { return ls[i].Lesson < ls[j].Lesson })
		out = append(out, trailOut{Trail: s.Trail, Started: count(s.Started), Completed: count(s.Completed),
			Rate: shown(s.Completed, s.Started), Lessons: ls})
	}
	return out
}

func buildQuestions(rows []db.QuizQuestionErrorsRow, limit int) []questionOut {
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
	out := make([]questionOut, 0, len(rows))
	for _, r := range rows {
		q := questionOut{Quiz: r.QuizID, Question: r.QuestionID, Answers: count(r.Answers)}
		if r.Answers >= minGroup {
			v := float64(r.Wrong) / float64(r.Answers)
			q.WrongRate = &v
		}
		out = append(out, q)
	}
	return out
}

const metricsUsage = "uso: metrics active|completion|quiz [--days N] [--limit N] [--json]"

// runMetrics imprime agregados anônimos de uso, só leitura. "active" conta só
// quem concluiu lição ou enviou quiz: quem apenas lê não aparece.
func runMetrics(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || (args[0] != "active" && args[0] != "completion" && args[0] != "quiz") {
		fmt.Fprintf(stderr, "%s\n\n%s\n", metricsUsage, usage)
		return 2
	}
	sub := args[0]
	fs := flag.NewFlagSet("metrics "+sub, flag.ContinueOnError)
	fs.SetOutput(stderr)
	days := fs.Int("days", 30, "janela em dias, contando hoje (só active; conta quem concluiu lição ou enviou quiz, não quem só leu)")
	limit := fs.Int("limit", 20, "máximo de questões (só quiz)")
	asJSON := fs.Bool("json", false, "emite JSON em vez de texto")
	store := dbFlags(fs)
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if *days < 1 || *limit < 1 {
		fmt.Fprintf(stderr, "metrics %s: --days e --limit devem ser maiores que zero\n", sub)
		return 2
	}
	sqlDB, err := db.Open(ctx, store())
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	defer sqlDB.Close()

	var data any
	switch sub {
	case "active":
		data, err = activeData(ctx, sqlDB, *days)
	case "completion":
		data, err = completionData(ctx, sqlDB)
	default:
		data, err = quizData(ctx, sqlDB, *limit)
	}
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	if data == nil {
		fmt.Fprintln(stdout, "sem dados")
		return 0
	}
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		enc.SetEscapeHTML(false)
		err = enc.Encode(data)
	} else {
		err = writeMetricsText(stdout, data)
	}
	if err != nil {
		fmt.Fprintf(stderr, "metrics %s: %v\n", sub, err)
		return 1
	}
	return 0
}

// Cada *Data devolve nil (interface vazia) quando não há dados.

func activeData(ctx context.Context, sqlDB *sql.DB, days int) (any, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	rows, err := db.New(sqlDB).ActiveLearnersPerDay(ctx, today.AddDate(0, 0, 1-days))
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	out := make([]activeOut, 0, len(rows))
	for _, r := range rows {
		out = append(out, activeOut{r.Day.Format("2006-01-02"), count(r.Learners)})
	}
	return out, nil
}

func completionData(ctx context.Context, sqlDB *sql.DB) (any, error) {
	q := db.New(sqlDB)
	lessons, err := q.LessonCompletionCounts(ctx)
	if err != nil || len(lessons) == 0 {
		return nil, err
	}
	// O conteúdo só é carregado quando há conclusões a mapear.
	rt, err := contentruntime.OpenDB(ctx, sqlDB, contentstore.New(sqlDB))
	if err != nil {
		if errors.Is(err, contentruntime.ErrNoContent) {
			return nil, errors.New("o banco não tem conteúdo publicado para ligar lições a trilhas")
		}
		return nil, err
	}
	paths := rt.LessonPaths()
	trailByLesson, _ := lessonTrails(paths)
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
	out := buildTrails(hist, lessons, paths)
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func quizData(ctx context.Context, sqlDB *sql.DB, limit int) (any, error) {
	rows, err := db.New(sqlDB).QuizQuestionErrors(ctx)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	return buildQuestions(rows, limit), nil
}

func pct(v *float64) string {
	if v == nil {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", *v*100)
}

func writeMetricsText(w io.Writer, data any) error {
	var b strings.Builder
	switch rows := data.(type) {
	case []activeOut:
		for _, r := range rows {
			fmt.Fprintf(&b, "%s  %s aprendizes\n", r.Day, r.Active)
		}
	case []trailOut:
		for _, t := range rows {
			fmt.Fprintf(&b, "%s  iniciaram %s  concluíram %s  taxa %s\n", t.Trail, t.Started, t.Completed, pct(t.Rate))
			for _, l := range t.Lessons {
				fmt.Fprintf(&b, "    %s  %s conclusões\n", l.Lesson, l.Completed)
			}
		}
	case []questionOut:
		for _, q := range rows {
			fmt.Fprintf(&b, "%s/%s  respostas %s  erro %s\n", q.Quiz, q.Question, q.Answers, pct(q.WrongRate))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
