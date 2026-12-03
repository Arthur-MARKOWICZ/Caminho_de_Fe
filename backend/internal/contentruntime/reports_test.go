package contentruntime

import (
	"errors"
	"strings"
	"testing"

	"caminho-de-fe/backend/internal/db"
)

func TestCreateReportValidatesAndStores(t *testing.T) {
	rt := mustLoad(t, fixtureContentDir(t))
	learner := testLearner(t, rt)
	valid := ReportInput{Kind: "lesson", ID: "primeira-licao", Problem: "typo", Body: "  Erro aqui  "}
	with := func(f func(*ReportInput)) ReportInput { in := valid; f(&in); return in }

	cases := []struct {
		name string
		in   ReportInput
		want error
	}{
		{"unknown target", with(func(in *ReportInput) { in.ID = "nao-existe" }), ErrReportTargetNotFound},
		{"unknown quiz", with(func(in *ReportInput) { in.Kind, in.ID = "quiz", "nao-existe" }), ErrReportTargetNotFound},
		{"invalid kind", with(func(in *ReportInput) { in.Kind = "catalog" }), ErrInvalidReport},
		{"invalid problem", with(func(in *ReportInput) { in.Problem = "grave" }), ErrInvalidReport},
		{"empty text", with(func(in *ReportInput) { in.Body = " \n " }), ErrInvalidReport},
		{"long text", with(func(in *ReportInput) { in.Body = strings.Repeat("é", 2001) }), ErrInvalidReport},
		{"bad email", with(func(in *ReportInput) { in.Email = "sem-arroba" }), ErrInvalidReport},
		{"long email", with(func(in *ReportInput) { in.Email = strings.Repeat("a", 250) + "@x.org" }), ErrInvalidReport},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if err := rt.CreateReport(ctx, learner, c.in); !errors.Is(err, c.want) {
				t.Errorf("err = %v, want %v", err, c.want)
			}
		})
	}
	if rows, err := rt.queries.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100}); err != nil || len(rows) != 0 {
		t.Fatalf("rejected reports stored: %+v, %v", rows, err)
	}

	okCases := []ReportInput{
		with(func(in *ReportInput) { in.Email = " Leitor@Example.com " }),
		{Kind: "quiz", ID: "primeira-licao", Problem: "other", Body: strings.Repeat("é", 2000)},
		{Kind: "library", ID: "como-usar-a-biblioteca", Problem: "doctrinal", Body: "x"},
		{Kind: "glossary", ID: "trilha", Problem: "historical", Body: "x"},
		{Kind: "timeline", ID: "ideia-do-caminhos-da-fe", Problem: "typo", Body: "x"},
	}
	for i, in := range okCases {
		l := learner
		if i == 1 {
			l = LearnerID{}
		}
		if err := rt.CreateReport(ctx, l, in); err != nil {
			t.Fatalf("CreateReport(%+v): %v", in, err)
		}
	}
	rows, err := rt.queries.ListContentReports(ctx, db.ListContentReportsParams{Limit: 100})
	if err != nil || len(rows) != len(okCases) {
		t.Fatalf("rows = %d, %v; want %d", len(rows), err, len(okCases))
	}
	first, anon := rows[len(rows)-1], rows[len(rows)-2]
	if first.Body != "Erro aqui" || first.ContactEmail.String != "leitor@example.com" || !first.LearnerID.Valid {
		t.Errorf("first = %+v; want trimmed body, normalized email, learner", first)
	}
	if anon.LearnerID.Valid || anon.ContactEmail.Valid {
		t.Errorf("anonymous = %+v; want no learner and no email", anon)
	}
}
