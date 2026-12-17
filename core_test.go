package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestSimulateDemo(t *testing.T) {
	s, err := Simulate(DemoScenarios())
	if err != nil || s.Count != 5 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.MostExpensive != "All-hands status" {
		t.Fatalf("most expensive = %s", s.MostExpensive)
	}
	if s.PotentialSavingYr <= 0 || s.AnnualCost <= 0 {
		t.Fatal("totals")
	}
	for _, r := range s.Reports {
		if len(r.Alternatives) != 3 || r.BestAlternative == "" {
			t.Fatalf("alternatives %+v", r)
		}
	}
}

func TestCostMath(t *testing.T) {
	// 6 people, 45+10 min, rate 60 -> 6*55/60*60 = 330 per meeting
	s, err := Simulate([]Scenario{{Name: "x", Participants: 6, DurationMin: 45, HourlyRate: 60,
		FrequencyMonth: 4, PrepMin: 10, ValueScore: 8, AsyncReplacePct: 25}})
	if err != nil {
		t.Fatal(err)
	}
	r := s.Reports[0]
	if r.CostPerMeeting != 330 || r.AnnualCost != 330*48 {
		t.Fatalf("cost %+v", r)
	}
	// async saves 80% of 25% = 20% of annual
	for _, a := range r.Alternatives {
		if a.Key == "async" && a.SavingPct != 20 {
			t.Fatalf("async pct %v", a.SavingPct)
		}
	}
}

func TestVerdicts(t *testing.T) {
	cases := []struct {
		s    Scenario
		want string
	}{
		{Scenario{Participants: 4, DurationMin: 30, ValueScore: 2}, "kill"},
		{Scenario{Participants: 4, DurationMin: 30, ValueScore: 8, AsyncReplacePct: 80}, "async"},
		{Scenario{Participants: 20, DurationMin: 30, ValueScore: 8}, "shrink"},
		{Scenario{Participants: 4, DurationMin: 30, ValueScore: 9}, "keep"},
	}
	for _, c := range cases {
		if got := Verdict(c.s); got != c.want {
			t.Errorf("%+v: %s != %s", c.s, got, c.want)
		}
	}
}

func TestSimulateErrors(t *testing.T) {
	if _, err := Simulate(nil); err == nil {
		t.Fatal("empty should fail")
	}
	bad := []Scenario{{Name: "x", Participants: 0, DurationMin: 30, FrequencyMonth: 1}}
	if _, err := Simulate(bad); err == nil {
		t.Fatal("zero participants should fail")
	}
	bad[0].Participants = 3
	bad[0].ValueScore = 11
	if _, err := Simulate(bad); err == nil {
		t.Fatal("value > 10 should fail")
	}
}

func TestExampleFile(t *testing.T) {
	raw, err := os.ReadFile("exemplo/cenarios.json")
	if err != nil {
		t.Fatal(err)
	}
	var req simulateRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		t.Fatal(err)
	}
	s, err := Simulate(req.Scenarios)
	if err != nil || s.Count != 5 {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoScenarios()), ChartSVG(DemoScenarios())
	if a != b || !strings.Contains(a, "All-hands status") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1284-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, `type="range"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	for _, key := range []string{"title", "subtitle", "sliders", "alternatives", "board", "run", "limits", "verdict", "peryear"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
