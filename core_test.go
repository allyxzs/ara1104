package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestParseAndFormatClock(t *testing.T) {
	if v, err := parseClock("23:30"); err != nil || v != 1410 {
		t.Fatalf("%d %v", v, err)
	}
	for _, bad := range []string{"24:00", "12:60", "1a:00", "1230", ""} {
		if _, err := parseClock(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
	if formatClock(-60) != "23:00" || formatClock(1500) != "01:00" {
		t.Fatal("formatClock wrap")
	}
}

func TestDurationCrossesMidnight(t *testing.T) {
	bed, _ := parseClock("23:30")
	wake, _ := parseClock("07:00")
	if durationMin(bed, wake) != 450 {
		t.Fatal("23:30->07:00 should be 450")
	}
	bed, _ = parseClock("01:30")
	wake, _ = parseClock("09:00")
	if durationMin(bed, wake) != 450 {
		t.Fatal("01:30->09:00 should be 450")
	}
}

func TestSignedShiftShortestPath(t *testing.T) {
	if signedShift(90, 1380) != -150 { // 01:30 -> 23:00 earlier
		t.Fatal("01:30->23:00")
	}
	if signedShift(1380, 60) != 120 { // 23:00 -> 01:00 later
		t.Fatal("23:00->01:00")
	}
	if signedShift(420, 420) != 0 {
		t.Fatal("same time")
	}
}

func TestDemoPlanStaircase(t *testing.T) {
	p, err := BuildPlan(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if p.Weeks != 10 || len(p.Steps) != 10 {
		t.Fatalf("weeks=%d steps=%d", p.Weeks, len(p.Steps))
	}
	first, last := p.Steps[0], p.Steps[9]
	if first.Bedtime != "01:15" || first.Wake != "08:45" || first.StartDate != "2026-12-21" {
		t.Fatalf("first %+v", first)
	}
	if last.Bedtime != "23:00" || last.Wake != "06:30" || !last.IsTarget || last.ProgressPercent != 100 {
		t.Fatalf("last %+v", last)
	}
	if last.StartDate != "2027-02-22" || p.CompletionDate != "2027-02-28" {
		t.Fatalf("dates %s %s", last.StartDate, p.CompletionDate)
	}
	for _, s := range p.Steps {
		if s.DurationMin != 450 {
			t.Fatalf("duration drift week %d: %d", s.Week, s.DurationMin)
		}
	}
	codes := map[string]bool{}
	for _, m := range p.Milestones {
		codes[m.Code] = true
	}
	for _, c := range []string{"start", "halfway", "bedtime_target", "wake_target", "complete"} {
		if !codes[c] {
			t.Errorf("missing milestone %s", c)
		}
	}
}

func TestUnevenShiftsArriveSeparately(t *testing.T) {
	p, err := BuildPlan(Request{
		CurrentBedtime: "00:00", CurrentWake: "08:00",
		TargetBedtime: "23:00", TargetWake: "07:30", // bed -60, wake -30
		PaceMinPerWeek: 15, StartDate: "2026-01-05",
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.Weeks != 4 {
		t.Fatalf("weeks %d", p.Weeks)
	}
	if p.Steps[1].Wake != "07:30" || p.Steps[1].Bedtime != "23:30" {
		t.Fatalf("week2 %+v", p.Steps[1])
	}
	if p.TargetDuration != 510 {
		t.Fatalf("target duration %d", p.TargetDuration)
	}
}

func TestAlreadyOnTargetAndWarnings(t *testing.T) {
	p, err := BuildPlan(Request{
		CurrentBedtime: "23:00", CurrentWake: "07:00",
		TargetBedtime: "23:00", TargetWake: "07:00",
		PaceMinPerWeek: 15, StartDate: "2026-01-05",
	})
	if err != nil || p.Weeks != 1 || !p.Steps[0].IsTarget {
		t.Fatalf("%+v %v", p, err)
	}
	found := false
	for _, w := range p.Warnings {
		if w == "already_on_target" {
			found = true
		}
	}
	if !found {
		t.Fatal("missing already_on_target warning")
	}
	p2, _ := BuildPlan(Request{
		CurrentBedtime: "02:00", CurrentWake: "08:00",
		TargetBedtime: "22:00", TargetWake: "05:00",
		PaceMinPerWeek: 45, StartDate: "2026-01-05",
	})
	joined := strings.Join(p2.Warnings, ",")
	for _, w := range []string{"big_shift", "fast_pace", "short_window"} {
		if !strings.Contains(joined, w) {
			t.Errorf("missing warning %s in %s", w, joined)
		}
	}
}

func TestPlanErrors(t *testing.T) {
	base := DemoRequest()
	for _, mut := range []func(*Request){
		func(r *Request) { r.PaceMinPerWeek = 4 },
		func(r *Request) { r.PaceMinPerWeek = 61 },
		func(r *Request) { r.StartDate = "21/12/2026" },
		func(r *Request) { r.CurrentBedtime = "25:00" },
		func(r *Request) { r.TargetWake = r.TargetBedtime },
	} {
		req := base
		mut(&req)
		if _, err := BuildPlan(req); err == nil {
			t.Errorf("should fail: %+v", req)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoRequest()), ChartSVG(DemoRequest())
	if a != b || !strings.Contains(a, "Weekly sleep staircase") || !strings.Contains(a, "#a78bfa") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1104-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "documentElement.lang"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// Same key set in the three dictionaries.
	keyRe := regexp.MustCompile(`([a-z_]+):"`)
	parts := strings.Split(pageHTML, "\npt:{")
	if len(parts) != 2 {
		t.Fatal("pt dictionary not found")
	}
	enPart := parts[0][strings.LastIndex(parts[0], "\nen:{"):]
	rest := strings.Split(parts[1], "\nes:{")
	if len(rest) != 2 {
		t.Fatal("es dictionary not found")
	}
	esPart := rest[1]
	if i := strings.Index(esPart, "}};"); i >= 0 {
		esPart = esPart[:i]
	}
	sets := map[string]map[string]bool{}
	for name, chunk := range map[string]string{"en": enPart, "pt": rest[0], "es": esPart} {
		sets[name] = map[string]bool{}
		for _, m := range keyRe.FindAllStringSubmatch(chunk, -1) {
			sets[name][m[1]] = true
		}
	}
	if len(sets["en"]) < 30 {
		t.Fatalf("en dictionary too small: %d keys", len(sets["en"]))
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Errorf("key %s missing in pt or es", k)
		}
	}
	for _, lang := range []string{"pt", "es"} {
		for k := range sets[lang] {
			if !sets["en"][k] {
				t.Errorf("key %s in %s but not en", k, lang)
			}
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "11040"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
