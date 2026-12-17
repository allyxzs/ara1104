package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func printPlan(p Plan, req Request, lang string) {
	titles := map[string]string{
		"en": "ARA 1104 — Healthy Sleep Plan (demo, 2026-12-17)",
		"pt": "ARA 1104 — Plano de Sono Saudável (demo, 2026-12-17)",
		"es": "ARA 1104 — Plan de Sueño Saludable (demo, 2026-12-17)",
	}
	weekWord := map[string]string{"en": "week", "pt": "semana", "es": "semana"}
	fmt.Println(titles[lang])
	fmt.Printf("%s → %s bedtime · %s → %s wake · %d min/week · %d weeks · %s … %s\n",
		req.CurrentBedtime, req.TargetBedtime, req.CurrentWake, req.TargetWake,
		p.PaceMinPerWeek, p.Weeks, p.StartDate, p.CompletionDate)
	for _, s := range p.Steps {
		fmt.Printf("- %s %2d  %s  bed %s  wake %s  %dh%02d  %3d%%\n",
			weekWord[lang], s.Week, s.StartDate, s.Bedtime, s.Wake,
			s.DurationMin/60, s.DurationMin%60, s.ProgressPercent)
	}
	notes := map[string]string{
		"en": "Arithmetic on your declared sleep window only — not medical advice or diagnosis.",
		"pt": "Aritmética apenas sobre a janela de sono declarada — não é orientação médica nem diagnóstico.",
		"es": "Aritmética solo sobre la ventana de sueño declarada — no es consejo médico ni diagnóstico.",
	}
	fmt.Println(notes[lang])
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
		fmt.Println("ara1104 1.0.0")
	case "demo":
		req := DemoRequest()
		p, err := BuildPlan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPlan(p, req, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1104 plan exemplo/plano.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req Request
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		p, err := BuildPlan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printPlan(p, req, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoRequest())), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
