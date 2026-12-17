package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1284 — Meeting Simulator (demo, 2026-12-17)",
		"pt": "ARA 1284 — Simulador de Reuniões (demo, 2026-12-17)",
		"es": "ARA 1284 — Simulador de Reuniones (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, r := range s.Reports {
		fmt.Printf("- %-28s %2dp %3dmin  %8.2f/meeting  %10.2f/yr  %7.1f h/yr  verdict %-6s best %s saves %.2f/yr\n",
			r.Name, r.Participants, r.DurationMin, r.CostPerMeeting, r.AnnualCost,
			r.PersonHoursYear, r.Verdict, r.BestAlternative, r.BestSavingYear)
	}
	fmt.Printf("%d scenarios · annual cost %.2f · %.1f person-hours/yr · potential saving %.2f/yr · most expensive %s\n",
		s.Count, s.AnnualCost, s.PersonHoursYear, s.PotentialSavingYr, s.MostExpensive)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

type simulateRequest struct {
	Scenarios []Scenario `json:"scenarios"`
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1284 1.0.0")
	case "demo":
		s, err := Simulate(DemoScenarios())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "simulate", "simular":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1284 simulate exemplo/cenarios.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req simulateRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Simulate(req.Scenarios)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoScenarios())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | simulate <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
