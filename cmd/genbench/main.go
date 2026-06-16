package main

import (
	"fmt"
	"os"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

func main() {
	projectRoot := os.Args[1]
	if projectRoot == "" {
		projectRoot = "."
	}
	if err := mapper.GenerateAndSaveBenchmarkData(projectRoot); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Benchmark data generated successfully in sample_data/")
}
