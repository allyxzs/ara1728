package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printResult(r Result) {
	b, _ := json.MarshalIndent(r, "", "  ")
	fmt.Println(string(b))
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: ara1728 <demo|notebook <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1728 1.0.0")
	case "demo":
		r, _ := Analyze(DemoInput())
		printResult(r)
	case "notebook":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1728 notebook <file.json>")
			os.Exit(1)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printResult(r)
	case "grafico":
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote", args[1])
		} else {
			fmt.Print(GraficoSVG())
		}
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1728 <demo|notebook <file.json>|grafico [out.svg]|serve|--version>")
		os.Exit(1)
	}
}
