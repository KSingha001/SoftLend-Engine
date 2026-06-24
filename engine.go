package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/softlend/engine/internal/engine"
	"github.com/softlend/engine/internal/loader"
)

func main() {
	mode       := flag.String("mode",   "",            "gap_analysis | eligibility")
	inputPath  := flag.String("input",  "",            "path to input JSON file")
	configPath := flag.String("config", "rules.yaml",  "path to rules YAML (default: rules.yaml)")
	flag.Parse()

	if *mode == "" || *inputPath == "" {
		fmt.Fprintln(os.Stderr, "Usage: engine --mode gap_analysis|eligibility --input <file.json> [--config rules.yaml]")
		os.Exit(1)
	}

	cfg, err := loader.LoadConfig(*configPath)
	if err != nil {
		fatalf("config error: %v", err)
	}

	data, err := loader.LoadJSON(*inputPath)
	if err != nil {
		fatalf("input error: %v", err)
	}

	var output interface{}

	switch *mode {
	case "gap_analysis":
		output, err = engine.AnalyseGaps(cfg, data)
	case "eligibility":
		output, err = engine.EvaluateEligibility(cfg, data)
	default:
		fatalf("unknown mode %q — use gap_analysis or eligibility", *mode)
	}

	if err != nil {
		fatalf("engine error: %v", err)
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(output); err != nil {
		fatalf("output error: %v", err)
	}
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
