package main

import (
	"fmt"
	"strings"
)

// ChartSVG draws the weekly staircase (bedtime lavender, wake cyan),
// deterministic byte-for-byte from the demo plan. Clock times are
// unwrapped relative to the current schedule so a shift crossing
// midnight stays a clean descending stair instead of wrapping.
func ChartSVG(req Request) string {
	p, err := BuildPlan(req)
	if err != nil {
		return ""
	}
	curBed, _ := parseClock(req.CurrentBedtime)
	curWake, _ := parseClock(req.CurrentWake)
	const x0, x1, yTop, yBot = 90.0, 830.0, 110.0, 400.0
	// unwrapped minute range across both stairs
	lo, hi := curBed, curBed
	for _, s := range p.Steps {
		for _, v := range []int{curBed + s.BedShiftMin, curWake + s.WakeShiftMin} {
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if hi-lo < 60 {
		hi = lo + 60
	}
	y := func(v int) float64 { return yBot - float64(v-lo)/float64(hi-lo)*(yBot-yTop) }
	n := len(p.Steps)
	x := func(i int) float64 {
		if n == 1 {
			return x0
		}
		return x0 + float64(i)/float64(n-1)*(x1-x0)
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 480" role="img" aria-label="Weekly sleep staircase">` + "\n")
	b.WriteString(`<rect width="880" height="480" fill="#0d0a1f"/><text x="40" y="48" font-family="monospace" font-size="24" font-weight="700" fill="#efeaff">ARA 1104 — Weekly sleep staircase</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="40" y="76" font-family="monospace" font-size="14" fill="#b8aee0">bedtime %s → %s · wake %s → %s · %d min/week · %d weeks</text>`+"\n",
		req.CurrentBedtime, req.TargetBedtime, req.CurrentWake, req.TargetWake, req.PaceMinPerWeek, p.Weeks))
	// hour gridlines on unwrapped axis
	for v := (lo/60)*60 - 60; v <= hi+60; v += 60 {
		yy := y(v)
		if yy < yTop-6 || yy > yBot+6 {
			continue
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.0f" y1="%.1f" x2="%.0f" y2="%.1f" stroke="#3b3266" stroke-dasharray="4 5"/><text x="34" y="%.1f" font-family="monospace" font-size="12" fill="#8f83c4">%s</text>`+"\n",
			x0, yy, x1, yy, yy+4, formatClock(v)))
	}
	stair := func(get func(Step) int, base int, color string) {
		var pts strings.Builder
		for i, s := range p.Steps {
			v := base + get(s)
			if i == 0 {
				pts.WriteString(fmt.Sprintf("M%.1f %.1f", x(i), y(v)))
			} else {
				pts.WriteString(fmt.Sprintf(" H%.1f V%.1f", x(i), y(v)))
			}
		}
		b.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="5" stroke-linejoin="round"/>`+"\n", pts.String(), color))
		for i, s := range p.Steps {
			b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.1f" r="6" fill="%s"/>`, x(i), y(base+get(s)), color))
		}
		b.WriteString("\n")
	}
	stair(func(s Step) int { return s.WakeShiftMin }, curWake, "#22d3ee")
	stair(func(s Step) int { return s.BedShiftMin }, curBed, "#a78bfa")
	for i, s := range p.Steps {
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="436" text-anchor="middle" font-family="monospace" font-size="13" fill="#b8aee0">w%d</text>`, x(i), s.Week))
	}
	b.WriteString(`<circle cx="560" cy="462" r="7" fill="#a78bfa"/><text x="574" y="467" font-family="monospace" font-size="14" fill="#efeaff">bedtime</text><circle cx="680" cy="462" r="7" fill="#22d3ee"/><text x="694" y="467" font-family="monospace" font-size="14" fill="#efeaff">wake</text>` + "\n</svg>\n")
	return b.String()
}
