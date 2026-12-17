package main

import (
	"fmt"
	"math"
	"time"
)

// Request describes a gradual sleep-schedule shift. Times are local clock
// times ("HH:MM", 24h); the plan only does calendar arithmetic on the
// sleep window you declare — it never measures or diagnoses actual sleep.
type Request struct {
	CurrentBedtime string `json:"current_bedtime"`
	CurrentWake    string `json:"current_wake"`
	TargetBedtime  string `json:"target_bedtime"`
	TargetWake     string `json:"target_wake"`
	PaceMinPerWeek int    `json:"pace_min_per_week"`
	StartDate      string `json:"start_date"` // YYYY-MM-DD, first day of week 1
}

type Step struct {
	Week            int    `json:"week"`
	StartDate       string `json:"start_date"`
	EndDate         string `json:"end_date"`
	Bedtime         string `json:"bedtime"`
	Wake            string `json:"wake"`
	DurationMin     int    `json:"duration_min"`
	BedShiftMin     int    `json:"bed_shift_min"`  // cumulative, signed
	WakeShiftMin    int    `json:"wake_shift_min"` // cumulative, signed
	RemainingMin    int    `json:"remaining_min"`  // largest remaining shift
	ProgressPercent int    `json:"progress_percent"`
	IsTarget        bool   `json:"is_target"`
}

type Milestone struct {
	Code string `json:"code"` // start|halfway|bedtime_target|wake_target|complete
	Week int    `json:"week"`
	Date string `json:"date"`
}

type Plan struct {
	Agent             string      `json:"agent"`
	ReferenceDate     string      `json:"reference_date"`
	StartDate         string      `json:"start_date"`
	CompletionDate    string      `json:"completion_date"`
	Weeks             int         `json:"weeks"`
	PaceMinPerWeek    int         `json:"pace_min_per_week"`
	BedShiftTotalMin  int         `json:"bed_shift_total_min"`
	WakeShiftTotalMin int         `json:"wake_shift_total_min"`
	CurrentDuration   int         `json:"current_duration_min"`
	TargetDuration    int         `json:"target_duration_min"`
	Steps             []Step      `json:"steps"`
	Milestones        []Milestone `json:"milestones"`
	Warnings          []string    `json:"warnings"` // arithmetic notes, not medical advice
}

func parseClock(s string) (int, error) {
	var h, m int
	if len(s) != 5 || s[2] != ':' {
		return 0, fmt.Errorf("invalid time %q (want HH:MM)", s)
	}
	if _, err := fmt.Sscanf(s, "%2d:%2d", &h, &m); err != nil {
		return 0, fmt.Errorf("invalid time %q (want HH:MM)", s)
	}
	// Sscanf would accept e.g. "1a:00" partially; verify digits explicitly.
	for _, i := range []int{0, 1, 3, 4} {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("invalid time %q (want HH:MM)", s)
		}
	}
	if h > 23 || m > 59 {
		return 0, fmt.Errorf("invalid time %q (want HH:MM)", s)
	}
	return h*60 + m, nil
}

func formatClock(min int) string {
	min = ((min % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", min/60, min%60)
}

// durationMin is the declared sleep window, crossing midnight when needed:
// bed 23:30 -> wake 07:00 is 450 minutes.
func durationMin(bed, wake int) int {
	d := (wake - bed + 1440) % 1440
	return d
}

// signedShift is the shortest signed move on a 24h clock, in (-720, 720]:
// 01:30 -> 23:00 is -150 (earlier), not +1290.
func signedShift(from, to int) int {
	d := ((to-from)%1440 + 1440) % 1440
	if d > 720 {
		d -= 1440
	}
	return d
}

func clampShift(total, pace, week int) int {
	moved := pace * week
	if total >= 0 {
		if moved > total {
			return total
		}
		return moved
	}
	if moved > -total {
		return total
	}
	return -moved
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// BuildPlan mounts the weekly staircase: each week bedtime and wake move
// at most pace minutes toward their targets (clamped on the final step),
// so the two clocks can arrive in different weeks when their shifts differ.
func BuildPlan(req Request) (Plan, error) {
	curBed, err := parseClock(req.CurrentBedtime)
	if err != nil {
		return Plan{}, err
	}
	curWake, err := parseClock(req.CurrentWake)
	if err != nil {
		return Plan{}, err
	}
	tgtBed, err := parseClock(req.TargetBedtime)
	if err != nil {
		return Plan{}, err
	}
	tgtWake, err := parseClock(req.TargetWake)
	if err != nil {
		return Plan{}, err
	}
	if req.PaceMinPerWeek < 5 || req.PaceMinPerWeek > 60 {
		return Plan{}, fmt.Errorf("pace_min_per_week must be between 5 and 60")
	}
	start, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return Plan{}, fmt.Errorf("invalid start_date %q (want YYYY-MM-DD)", req.StartDate)
	}
	curDur, tgtDur := durationMin(curBed, curWake), durationMin(tgtBed, tgtWake)
	if curDur == 0 || tgtDur == 0 {
		return Plan{}, fmt.Errorf("bedtime and wake time must differ")
	}
	bedTotal := signedShift(curBed, tgtBed)
	wakeTotal := signedShift(curWake, tgtWake)
	biggest := abs(bedTotal)
	if abs(wakeTotal) > biggest {
		biggest = abs(wakeTotal)
	}
	weeks := int(math.Ceil(float64(biggest) / float64(req.PaceMinPerWeek)))
	if weeks < 1 {
		weeks = 1 // already on target: one maintenance week
	}
	if weeks > 52 {
		return Plan{}, fmt.Errorf("plan would take %d weeks; increase the pace", weeks)
	}
	p := Plan{
		Agent: "ara1104", ReferenceDate: "2026-12-17",
		StartDate: req.StartDate, Weeks: weeks, PaceMinPerWeek: req.PaceMinPerWeek,
		BedShiftTotalMin: bedTotal, WakeShiftTotalMin: wakeTotal,
		CurrentDuration: curDur, TargetDuration: tgtDur,
		Warnings: []string{},
	}
	halfwayDone, bedDone, wakeDone := false, false, false
	for week := 1; week <= weeks; week++ {
		bedShift := clampShift(bedTotal, req.PaceMinPerWeek, week)
		wakeShift := clampShift(wakeTotal, req.PaceMinPerWeek, week)
		bed, wake := curBed+bedShift, curWake+wakeShift
		remaining := abs(bedTotal - bedShift)
		if r := abs(wakeTotal - wakeShift); r > remaining {
			remaining = r
		}
		progress := 100
		if biggest > 0 {
			progress = (biggest - remaining) * 100 / biggest
		}
		ws := start.AddDate(0, 0, 7*(week-1))
		step := Step{
			Week: week, StartDate: ws.Format("2006-01-02"),
			EndDate:         ws.AddDate(0, 0, 6).Format("2006-01-02"),
			Bedtime:         formatClock(bed),
			Wake:            formatClock(wake),
			DurationMin:     durationMin(((bed%1440)+1440)%1440, ((wake%1440)+1440)%1440),
			BedShiftMin:     bedShift,
			WakeShiftMin:    wakeShift,
			RemainingMin:    remaining,
			ProgressPercent: progress,
			IsTarget:        remaining == 0,
		}
		p.Steps = append(p.Steps, step)
		if week == 1 {
			p.Milestones = append(p.Milestones, Milestone{"start", week, step.StartDate})
		}
		if !halfwayDone && progress >= 50 && biggest > 0 {
			p.Milestones = append(p.Milestones, Milestone{"halfway", week, step.StartDate})
			halfwayDone = true
		}
		if !bedDone && bedShift == bedTotal {
			p.Milestones = append(p.Milestones, Milestone{"bedtime_target", week, step.StartDate})
			bedDone = true
		}
		if !wakeDone && wakeShift == wakeTotal {
			p.Milestones = append(p.Milestones, Milestone{"wake_target", week, step.StartDate})
			wakeDone = true
		}
		if week == weeks {
			p.CompletionDate = step.EndDate
			p.Milestones = append(p.Milestones, Milestone{"complete", week, step.EndDate})
		}
	}
	if biggest == 0 {
		p.Warnings = append(p.Warnings, "already_on_target")
	}
	if biggest > 180 {
		p.Warnings = append(p.Warnings, "big_shift")
	}
	if req.PaceMinPerWeek > 30 {
		p.Warnings = append(p.Warnings, "fast_pace")
	}
	if curDur < 420 || tgtDur < 420 {
		p.Warnings = append(p.Warnings, "short_window")
	}
	if curDur > 570 || tgtDur > 570 {
		p.Warnings = append(p.Warnings, "long_window")
	}
	return p, nil
}

func DemoRequest() Request {
	return Request{
		CurrentBedtime: "01:30", CurrentWake: "09:00",
		TargetBedtime: "23:00", TargetWake: "06:30",
		PaceMinPerWeek: 15, StartDate: "2026-12-21",
	}
}
