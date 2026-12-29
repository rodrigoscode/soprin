package wisprflow

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"soprin/internal/clock"
)

func fakeResults(t *testing.T, rows ...string) (*Flow, *int) {
	t.Helper()
	data := t.TempDir()
	dir := filepath.Join(data, "meetings", "m1")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	refined := `{"timestamp":"00:00","text":"Oi, tudo bem?","speaker":{"id":1,"source":"refined"}}
{"timestamp":"01:05","text":" Tudo. Vamos lá.","speaker":{"id":2,"source":"refined"}}
{"timestamp":"01:07","text":"   ","speaker":{"id":2}}
`
	if err := os.WriteFile(filepath.Join(dir, "refined.ndjson"), []byte(refined), 0o644); err != nil {
		t.Fatal(err)
	}
	calls := 0
	f := &Flow{clk: clock.NewFake(time.Date(2026, 12, 28, 20, 0, 0, 0, time.UTC)), data: data,
		Started: time.Minute, Wait: 10 * time.Minute, Every: 5 * time.Second,
		query: func(_ context.Context, sql string) ([]byte, error) {
			if !strings.Contains(sql, "title = 'Daily d''Ana'") {
				t.Errorf("consulta sem o título escapado: %s", sql)
			}
			r := rows[min(calls, len(rows)-1)]
			calls++
			return []byte(r), nil
		}}
	return f, &calls
}

const assignments = `{\"1\":{\"user\":null,\"mic\":null,\"llm\":{\"name\":\"Ana Lima\"}},\"2\":{\"mic\":{\"name\":\"Rodrigo\"}}}`

func TestTrazOResumoEATranscricaoRevisadaDoFlow(t *testing.T) {
	f, calls := fakeResults(t,
		`[{"id":"m1","refineStatus":"running","summaryReady":0,"summary":"","speakerAssignments":""}]`,
		`[{"id":"m1","refineStatus":"complete","summaryReady":1,"summary":"Ok.\n- (<@speaker:1>) manda o plano para <@person3:n=Alex%20Sodix>; <@speaker:7> confirma.","speakerAssignments":"`+assignments+`"}]`)
	res, err := f.Results(context.Background(), "Daily d'Ana", f.clk.Now())
	if err != nil {
		t.Fatal(err)
	}
	if *calls != 2 {
		t.Errorf("perguntou %d vezes, quero 2: esperar enquanto o Flow refina", *calls)
	}
	if want := "Ok.\n- (Ana Lima) manda o plano para Alex Sodix; Pessoa 7 confirma."; res.Summary != want {
		t.Errorf("resumo %q, quero %q", res.Summary, want)
	}
	if len(res.Lines) != 2 {
		t.Fatalf("linhas %+v", res.Lines)
	}
	if l := res.Lines[1]; l.Voice != 2 || !l.Me || l.Name != "Rodrigo" || l.Start != 65*time.Second || l.Text != "Tudo. Vamos lá." {
		t.Errorf("linha %+v", l)
	}
	if l := res.Lines[0]; l.Me || l.Name != "Ana Lima" {
		t.Errorf("linha %+v", l)
	}
}

func TestReuniaoCurtaNaoTemResumoDoFlow(t *testing.T) {
	f, _ := fakeResults(t, `[{"id":"m1","refineStatus":"","summaryReady":0,"summary":"","speakerAssignments":""}]`)
	if _, err := f.Results(context.Background(), "Daily d'Ana", f.clk.Now()); !errors.Is(err, ErrNoSummary) {
		t.Fatalf("erro %v, quero ErrNoSummary depois de Started sem o Flow começar", err)
	}
}
