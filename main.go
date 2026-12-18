package main

// CLI: demo | bundle <file.json> | grafico [path] | serve | --version [--lang en|pt|es]

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	raw := os.Args[1:]
	args := []string{}
	for i := 0; i < len(raw); i++ {
		if raw[i] == "--lang" {
			if i+1 >= len(raw) || (raw[i+1] != "en" && raw[i+1] != "pt" && raw[i+1] != "es") {
				fmt.Fprintln(os.Stderr, "error: --lang must be en|pt|es")
				os.Exit(2)
			}
			i++
		} else {
			args = append(args, raw[i])
		}
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	fail := func(err error) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	printJSON := func(result BundleResult) {
		data, _ := json.MarshalIndent(result, "", "  ")
		fmt.Println(string(data))
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1948 1.0.0")
	case "demo":
		result, err := bundle(demoInput())
		if err != nil {
			fail(err)
		}
		printJSON(result)
	case "bundle":
		if len(args) < 2 {
			fail(fmt.Errorf("usage: ara1948 bundle <file.json>"))
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fail(err)
		}
		var in BundleInput
		if err := json.Unmarshal(data, &in); err != nil {
			fail(err)
		}
		result, err := bundle(in)
		if err != nil {
			fail(err)
		}
		printJSON(result)
	case "grafico":
		path := "assets/grafico.svg"
		if len(args) > 1 {
			path = args[1]
		}
		if err := os.WriteFile(path, []byte(graficoSVG()), 0o644); err != nil {
			fail(err)
		}
		fmt.Println(path)
	case "serve":
		if err := serve(); err != nil {
			fail(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: ara1948 demo|bundle <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
		os.Exit(2)
	}
}
