package main

import (
	"fmt"
	"strings"
)

// ChartSVG renders annual cost vs. best-alternative cost per scenario,
// deterministic byte-for-byte.
func ChartSVG(scenarios []Scenario) string {
	s, err := Simulate(scenarios)
	if err != nil {
		return ""
	}
	max := 1.0
	for _, r := range s.Reports {
		if r.AnnualCost > max {
			max = r.AnnualCost
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 520" role="img" aria-label="Annual meeting cost by scenario">` + "\n")
	b.WriteString(`<rect width="880" height="520" fill="#1c1206"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#fff7e6">ARA 1284 — Annual cost: now (amber) vs best alternative (pale)</text>` + "\n")
	for i, r := range s.Reports {
		y := 80 + i*82
		w := r.AnnualCost / max * 400
		best := r.AnnualCost - r.BestSavingYear
		wb := best / max * 400
		b.WriteString(fmt.Sprintf(`<text x="40" y="%d" font-family="monospace" font-size="15" fill="#fde68a">%s</text>`, y+16, r.Name))
		b.WriteString(fmt.Sprintf(`<rect x="310" y="%d" width="%.1f" height="22" rx="7" fill="#f59e0b"/>`, y, w))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="14" font-weight="700" fill="#ffffff">%.0f/yr</text>`, 320+w, y+16, r.AnnualCost))
		b.WriteString(fmt.Sprintf(`<rect x="310" y="%d" width="%.1f" height="16" rx="6" fill="#fde68a" opacity="0.75"/>`, y+28, wb))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%d" font-family="monospace" font-size="13" fill="#fde68a">%.0f/yr (%s)</text>`+"\n", 320+wb, y+41, best, r.BestAlternative))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
