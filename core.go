package main

import (
	"fmt"
	"math"
	"sort"
)

// Scenario is one meeting pattern to simulate. Money is in whatever
// currency unit the hourly rate uses; the agent never converts.
type Scenario struct {
	Name            string  `json:"name"`
	Participants    int     `json:"participants"`
	DurationMin     int     `json:"duration_min"`
	HourlyRate      float64 `json:"hourly_rate"`       // average loaded cost per person-hour
	FrequencyMonth  float64 `json:"frequency_month"`   // occurrences per month
	PrepMin         int     `json:"prep_min"`          // prep minutes per participant
	RoomCost        float64 `json:"room_cost"`         // room/tools cost per occurrence
	ValueScore      float64 `json:"value_score"`       // 0..10 perceived value
	AsyncReplacePct float64 `json:"async_replace_pct"` // 0..100 share replaceable async
}

type Alternative struct {
	Key           string  `json:"key"` // shorten|trim|async
	AnnualCost    float64 `json:"annual_cost"`
	AnnualSaving  float64 `json:"annual_saving"`
	SavingPct     float64 `json:"saving_pct"`
	PersonHoursYr float64 `json:"person_hours_year"`
}

type Report struct {
	Name            string        `json:"name"`
	Participants    int           `json:"participants"`
	DurationMin     int           `json:"duration_min"`
	CostPerMeeting  float64       `json:"cost_per_meeting"`
	MonthlyCost     float64       `json:"monthly_cost"`
	AnnualCost      float64       `json:"annual_cost"`
	PersonHoursYear float64       `json:"person_hours_year"`
	CostPerDecision float64       `json:"cost_per_decision"` // assumes value_score/2 decisions
	Verdict         string        `json:"verdict"`           // keep|shrink|async|kill
	Alternatives    []Alternative `json:"alternatives"`
	BestAlternative string        `json:"best_alternative"`
	BestSavingYear  float64       `json:"best_saving_year"`
}

type Summary struct {
	Agent             string   `json:"agent"`
	Date              string   `json:"date"`
	Count             int      `json:"count"`
	AnnualCost        float64  `json:"annual_cost"`
	PersonHoursYear   float64  `json:"person_hours_year"`
	PotentialSavingYr float64  `json:"potential_saving_year"`
	MostExpensive     string   `json:"most_expensive"`
	Reports           []Report `json:"reports"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// costOf is the full loaded cost of one occurrence.
func costOf(participants, durationMin, prepMin int, rate, room float64) float64 {
	return float64(participants)*(float64(durationMin+prepMin)/60)*rate + room
}

func personHours(participants, durationMin, prepMin int, freqMonth float64) float64 {
	return float64(participants) * float64(durationMin+prepMin) / 60 * freqMonth * 12
}

// Verdict from value vs. replaceability and size.
func Verdict(s Scenario) string {
	switch {
	case s.ValueScore < 3:
		return "kill"
	case s.AsyncReplacePct >= 60:
		return "async"
	case s.Participants > 8 || s.DurationMin > 60 || s.ValueScore < 6:
		return "shrink"
	default:
		return "keep"
	}
}

func Simulate(scenarios []Scenario) (Summary, error) {
	if len(scenarios) == 0 {
		return Summary{}, fmt.Errorf("no scenarios")
	}
	sum := Summary{Agent: "ara1284", Date: "2026-12-17", Count: len(scenarios)}
	for _, s := range scenarios {
		if s.Name == "" {
			return Summary{}, fmt.Errorf("scenario without name")
		}
		if s.Participants <= 0 || s.DurationMin <= 0 || s.FrequencyMonth <= 0 {
			return Summary{}, fmt.Errorf("participants/duration/frequency must be > 0 in %s", s.Name)
		}
		if s.HourlyRate < 0 || s.PrepMin < 0 || s.RoomCost < 0 {
			return Summary{}, fmt.Errorf("negative cost input in %s", s.Name)
		}
		if s.ValueScore < 0 || s.ValueScore > 10 || s.AsyncReplacePct < 0 || s.AsyncReplacePct > 100 {
			return Summary{}, fmt.Errorf("value_score 0..10 and async_replace_pct 0..100 in %s", s.Name)
		}
		per := costOf(s.Participants, s.DurationMin, s.PrepMin, s.HourlyRate, s.RoomCost)
		annual := per * s.FrequencyMonth * 12
		decisions := math.Max(0.5, s.ValueScore/2)
		r := Report{
			Name: s.Name, Participants: s.Participants, DurationMin: s.DurationMin,
			CostPerMeeting: round2(per), MonthlyCost: round2(per * s.FrequencyMonth),
			AnnualCost: round2(annual), PersonHoursYear: round2(personHours(s.Participants, s.DurationMin, s.PrepMin, s.FrequencyMonth)),
			CostPerDecision: round2(per / decisions), Verdict: Verdict(s),
		}
		// Alternatives: shorten by 25% (min 15 min), trim room to 70%
		// (min 2 people), replace the async share of occurrences
		// (async write-up costs 20% of a live occurrence).
		shortDur := int(math.Max(15, math.Round(float64(s.DurationMin)*0.75)))
		trimPeople := int(math.Max(2, math.Ceil(float64(s.Participants)*0.7)))
		alts := []struct {
			key    string
			annual float64
			hours  float64
		}{
			{"shorten", costOf(s.Participants, shortDur, s.PrepMin, s.HourlyRate, s.RoomCost) * s.FrequencyMonth * 12,
				personHours(s.Participants, shortDur, s.PrepMin, s.FrequencyMonth)},
			{"trim", costOf(trimPeople, s.DurationMin, s.PrepMin, s.HourlyRate, s.RoomCost) * s.FrequencyMonth * 12,
				personHours(trimPeople, s.DurationMin, s.PrepMin, s.FrequencyMonth)},
			{"async", annual * (1 - 0.8*s.AsyncReplacePct/100),
				r.PersonHoursYear * (1 - 0.8*s.AsyncReplacePct/100)},
		}
		for _, a := range alts {
			saving := annual - a.annual
			pct := 0.0
			if annual > 0 {
				pct = saving / annual * 100
			}
			r.Alternatives = append(r.Alternatives, Alternative{
				Key: a.key, AnnualCost: round2(a.annual), AnnualSaving: round2(saving),
				SavingPct: round2(pct), PersonHoursYr: round2(a.hours),
			})
			if saving > r.BestSavingYear {
				r.BestSavingYear = round2(saving)
				r.BestAlternative = a.key
			}
		}
		sum.AnnualCost += annual
		sum.PersonHoursYear += r.PersonHoursYear
		sum.PotentialSavingYr += r.BestSavingYear
		sum.Reports = append(sum.Reports, r)
	}
	sort.SliceStable(sum.Reports, func(i, j int) bool { return sum.Reports[i].AnnualCost > sum.Reports[j].AnnualCost })
	sum.AnnualCost = round2(sum.AnnualCost)
	sum.PersonHoursYear = round2(sum.PersonHoursYear)
	sum.PotentialSavingYr = round2(sum.PotentialSavingYr)
	sum.MostExpensive = sum.Reports[0].Name
	return sum, nil
}

func DemoScenarios() []Scenario {
	return []Scenario{
		{Name: "Weekly product sync", Participants: 6, DurationMin: 45, HourlyRate: 60, FrequencyMonth: 4.33, PrepMin: 10, RoomCost: 0, ValueScore: 8, AsyncReplacePct: 25},
		{Name: "All-hands status", Participants: 28, DurationMin: 60, HourlyRate: 55, FrequencyMonth: 4.33, PrepMin: 5, RoomCost: 20, ValueScore: 4, AsyncReplacePct: 80},
		{Name: "Design critique", Participants: 14, DurationMin: 90, HourlyRate: 70, FrequencyMonth: 2, PrepMin: 20, RoomCost: 0, ValueScore: 7, AsyncReplacePct: 30},
		{Name: "Daily standup", Participants: 8, DurationMin: 15, HourlyRate: 60, FrequencyMonth: 21, PrepMin: 0, RoomCost: 0, ValueScore: 6, AsyncReplacePct: 50},
		{Name: "Legacy steering committee", Participants: 12, DurationMin: 120, HourlyRate: 90, FrequencyMonth: 1, PrepMin: 30, RoomCost: 50, ValueScore: 2, AsyncReplacePct: 70},
	}
}
