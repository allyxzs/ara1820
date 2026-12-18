package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

var titles = map[string]string{
	"en": "Hostel and Guesthouse Planner",
	"pt": "Planejador de Hostels e Pousadas",
	"es": "Planificador de Hostales y Pensiones",
}

func show(r Result, lang string) {
	title := titles[lang]
	if title == "" {
		title = titles["en"]
	}
	fmt.Printf("ARA 1820 — %s (demo, 2026-12-18)\n", title)
	for _, c := range r.Cards {
		extra := ""
		if len(c.Flags) > 0 {
			extra = "  [" + strings.Join(c.Flags, ", ") + "]"
		}
		fmt.Printf("- %-24s %v%s\n", c.Name, c.Score, extra)
	}
	fmt.Printf("%d options · best: %s · average score %v\n", r.Summary.Count, r.Summary.Best, r.Summary.AvgScore)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			args = append(args[:i], args[i+2:]...)
			break
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version":
		fmt.Println("ara1820 1.0.0")
	case "demo":
		show(Demo(), lang)
	case "plan":
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in struct {
			Hostels []Hostel `json:"hostels"`
		}
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := Analyze(in.Hostels)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		show(r, lang)
	case "grafico":
		svg := GraficoSVG(Demo())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("usage: ara1820 [demo|plan FILE|grafico [FILE]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
