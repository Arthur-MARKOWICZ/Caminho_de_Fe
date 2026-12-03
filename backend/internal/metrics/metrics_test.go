package metrics

import (
	"encoding/json"
	"testing"

	"caminho-de-fe/backend/internal/db"
)

func TestCountMasksSmallValues(t *testing.T) {
	for n, want := range map[Count]string{0: "<5", 4: "<5", 5: "5", 120: "120"} {
		raw, _ := json.Marshal(n)
		var back any
		_ = json.Unmarshal(raw, &back)
		if want == "<5" && back != "<5" || want != "<5" && back != float64(n) || n.String() != want {
			t.Errorf("count(%d) = %q / %s; want %q", n, n.String(), raw, want)
		}
	}
}

func TestTrailStatsAndLessonTrails(t *testing.T) {
	trailByLesson, totals := LessonTrails(map[string]string{
		"a": "/trilhas/t1/cursos/c/modulos/m/licoes/a",
		"b": "/trilhas/t1/cursos/c/modulos/m/licoes/b",
		"x": "/outra/rota",
	})
	if len(trailByLesson) != 2 || totals["t1"] != 2 {
		t.Fatalf("LessonTrails = %v, %v", trailByLesson, totals)
	}
	// 3 aprendizes com 1 lição e 1 com as 2: 4 iniciaram, 1 concluiu.
	stats := trailStats([]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 1, Learners: 3}, {TrailID: "t1", Done: 2, Learners: 1}}, totals)
	if len(stats) != 1 || stats[0].Started != 4 || stats[0].Completed != 1 {
		t.Fatalf("trailStats = %+v", stats)
	}
	if r, _ := stats[0].rate(); r != 0.25 {
		t.Errorf("rate = %v, want 0.25", r)
	}
	// Com menos de 5 iniciantes a taxa não é exibida.
	out := buildTrails([]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 2, Learners: 4}},
		[]db.LessonCompletionCountsRow{{LessonID: "a", Learners: 4}, {LessonID: "fantasma", Learners: 9}},
		map[string]string{"a": "/trilhas/t1/x", "b": "/trilhas/t1/y"})
	if len(out) != 1 || out[0].Rate != nil || len(out[0].Lessons) != 1 {
		t.Errorf("buildTrails = %+v", out)
	}
}

// Trilha pequena (4 iniciaram, 1 concluiu): o JSON mascara tudo e não traz taxa.
func TestSmallTrailJSONIsMasked(t *testing.T) {
	trails := buildTrails(
		[]db.TrailCompletionHistogramRow{{TrailID: "t1", Done: 1, Learners: 3}, {TrailID: "t1", Done: 2, Learners: 1}},
		[]db.LessonCompletionCountsRow{{LessonID: "a", Learners: 4}},
		map[string]string{"a": "/trilhas/t1/x", "b": "/trilhas/t1/y"})
	raw, err := json.Marshal(trails)
	if err != nil {
		t.Fatal(err)
	}
	var back []map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if _, hasRate := back[0]["rate"]; hasRate || back[0]["started"] != "<5" || back[0]["completed"] != "<5" {
		t.Errorf("json = %s", raw)
	}
}
