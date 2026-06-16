package main

import (
	"archive/zip"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/chaosforge/fhir-contract-generator/internal/contract"
	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
	"github.com/chaosforge/fhir-contract-generator/internal/parser"
	"github.com/chaosforge/fhir-contract-generator/internal/review"
)

var (
	version    = "0.1.0"
	inputFile  string
	outputDir  string
	reviewMode bool
	batchDir   string
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "fhir-contract-generator",
		Short: "FHIR R4 contract generator for LIS/PACS interfaces",
		Long:  `LIS/PACS FHIR interface contract auto-generator. Generates FHIR R4 mapping drafts from YAML/JSON interface documents.`,
		Run:   run,
	}

	rootCmd.Flags().StringVarP(&inputFile, "input", "i", "", "Input YAML/JSON file path")
	rootCmd.Flags().StringVarP(&outputDir, "output", "o", "", "Output directory for generated contract")
	rootCmd.Flags().BoolVarP(&reviewMode, "review", "r", false, "Interactive review mode for mapping confirmation")
	rootCmd.Flags().StringVarP(&batchDir, "batch", "b", "", "Batch mode: directory containing YAML/JSON files to process")

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("fhir-contract-generator version %s\n", version)
		},
	})

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(cmd *cobra.Command, args []string) {
	if batchDir != "" {
		runBatch(cmd, args)
		return
	}
	if inputFile == "" {
		fmt.Fprintln(os.Stderr, "Error: --input is required")
		os.Exit(1)
	}
	if outputDir == "" {
		fmt.Fprintln(os.Stderr, "Error: --output is required")
		os.Exit(1)
	}
	fmt.Printf("Input: %s\nOutput: %s\n", inputFile, outputDir)

	if reviewMode {
		runReview(cmd, args)
		return
	}

	start := time.Now()

	// Parse input file
	ext := filepath.Ext(inputFile)
	var fields []parser.Field
	var parseErrs *parser.ParseErrors

	if ext == ".yaml" || ext == ".yml" {
		fields, parseErrs = parser.ParseYAMLFile(inputFile)
	} else if ext == ".json" {
		fields, parseErrs = parser.ParseJSONFile(inputFile)
	} else {
		// Try YAML first, then JSON
		fields, parseErrs = parser.ParseYAMLFile(inputFile)
		if parseErrs.HasErrors() {
			fields, parseErrs = parser.ParseJSONFile(inputFile)
		}
	}

	if parseErrs.HasErrors() {
		fmt.Fprintf(os.Stderr, "Error: failed to parse input file: %s\n", parseErrs.Error())
		os.Exit(1)
	}

	if len(fields) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no fields found in input file")
		os.Exit(1)
	}

	fmt.Printf("Parsed %d fields from input\n", len(fields))

	// Run mapper
	mappings, mapErr := mapper.MapBatch(fields)
	if mapErr != nil {
		fmt.Fprintf(os.Stderr, "Error: mapping failed: %v\n", mapErr)
		os.Exit(1)
	}
	fmt.Printf("Mapped %d fields\n", len(mappings))

	// Create output directory
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create output directory: %v\n", err)
		os.Exit(1)
	}

	// Generate outputs
	md, err := contract.GenerateMarkdown(mappings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to generate markdown: %v\n", err)
		os.Exit(1)
	}

	schema, err := contract.GenerateJSONSchema(mappings)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to generate JSON schema: %v\n", err)
		os.Exit(1)
	}

	html, err := contract.GeneratePrintableHTML(mappings, contract.PrintableOptions{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to generate HTML: %v\n", err)
		os.Exit(1)
	}

	// Write outputs
	mdPath := filepath.Join(outputDir, "contract.md")
	if err := os.WriteFile(mdPath, []byte(md), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to write markdown: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", mdPath)

	schemaPath := filepath.Join(outputDir, "contract.schema.json")
	if err := os.WriteFile(schemaPath, []byte(schema), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to write JSON schema: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", schemaPath)

	htmlPath := filepath.Join(outputDir, "contract.html")
	if err := os.WriteFile(htmlPath, []byte(html), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to write HTML: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", htmlPath)

	duration := time.Since(start)
	summary := buildSummary(mappings)
	fmt.Printf("\nGeneration complete in %v\n", duration)
	fmt.Printf("Summary: total=%d, mapped=%d, unmapped=%d\n",
		summary.TotalFields, summary.MappedFields, summary.UnmappedFields)
	fmt.Printf("  HIGH: %d, MEDIUM: %d, LOW: %d, NONE: %d\n",
		summary.HighConfidence, summary.MediumConfidence, summary.LowConfidence, summary.NoConfidence)
}

func buildSummary(mappings []mapper.FieldMapping) contract.ContractSummary {
	s := contract.ContractSummary{TotalFields: len(mappings), MappedFields: len(mappings)}
	for _, m := range mappings {
		switch m.Confidence {
		case mapper.ConfidenceHigh:
			s.HighConfidence++
		case mapper.ConfidenceMedium:
			s.MediumConfidence++
		case mapper.ConfidenceLow:
			s.LowConfidence++
		default:
			s.NoConfidence++
		}
	}
	return s
}

func runReview(cmd *cobra.Command, args []string) {
	start := time.Now()

	// Parse input file (same as normal mode)
	ext := filepath.Ext(inputFile)
	var fields []parser.Field
	var parseErrs *parser.ParseErrors

	if ext == ".yaml" || ext == ".yml" {
		fields, parseErrs = parser.ParseYAMLFile(inputFile)
	} else if ext == ".json" {
		fields, parseErrs = parser.ParseJSONFile(inputFile)
	} else {
		fields, parseErrs = parser.ParseYAMLFile(inputFile)
		if parseErrs.HasErrors() {
			fields, parseErrs = parser.ParseJSONFile(inputFile)
		}
	}

	if parseErrs.HasErrors() {
		fmt.Fprintf(os.Stderr, "Error: failed to parse input file: %s\n", parseErrs.Error())
		os.Exit(1)
	}

	if len(fields) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no fields found in input file")
		os.Exit(1)
	}

	fmt.Printf("Parsed %d fields from input\n", len(fields))

	// Run mapper to get initial mappings
	mappings, mapErr := mapper.MapBatch(fields)
	if mapErr != nil {
		fmt.Fprintf(os.Stderr, "Error: mapping failed: %v\n", mapErr)
		os.Exit(1)
	}
	fmt.Printf("Mapped %d fields\n", len(mappings))

	// Determine output path for reviewed contract
	outputPath := filepath.Join(outputDir, "contract.reviewed.json")

	// Create review session
	session := review.NewReviewSession(fields, mappings, outputPath)

	// Run interactive review
	if err := session.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error during review: %v\n", err)
		os.Exit(1)
	}

	duration := time.Since(start)
	fmt.Printf("\nReview session completed in %v\n", duration)
}

// BatchResult holds the result of processing a single file.
type BatchResult struct {
	InputPath  string
	OutputDir  string
	Success    bool
	Error      string
	FieldCount int
	MappedCount int
	Duration   time.Duration
}

// BatchSummary holds aggregated results across all processed files.
type BatchSummary struct {
	TotalFiles     int
	SuccessCount   int
	FailureCount   int
	TotalFields    int
	TotalMapped    int
	TotalUnmapped  int
	TotalDuration  time.Duration
	FailureFiles   []string
}

func runBatch(cmd *cobra.Command, args []string) {
	if outputDir == "" {
		fmt.Fprintln(os.Stderr, "Error: --output is required in batch mode")
		os.Exit(1)
	}

	// Scan directory for YAML/JSON files
	files, err := scanBatchDir(batchDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to scan directory: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no YAML/JSON files found in directory")
		os.Exit(1)
	}

	fmt.Printf("Found %d files to process\n", len(files))

	// Create output directory structure
	batchOutputDir := filepath.Join(outputDir, "batch_output")
	if err := os.MkdirAll(batchOutputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to create output directory: %v\n", err)
		os.Exit(1)
	}

	// Process files with worker pool
	workerCount := runtime.NumCPU()
	if workerCount > 8 {
		workerCount = 8
	}
	if len(files) < workerCount {
		workerCount = len(files)
	}

	results := processBatchFiles(files, batchOutputDir, workerCount)

	// Build summary
	summary := buildBatchSummary(results)

	// Generate ZIP package
	zipPath := filepath.Join(outputDir, "batch_results.zip")
	if err := generateBatchZip(batchOutputDir, zipPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to generate ZIP package: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %s\n", zipPath)

	// Print summary report
	printBatchSummary(summary)
}

func scanBatchDir(dir string) ([]string, error) {
	var files []string
	patterns := []string{"*.yaml", "*.yml", "*.json"}

	for _, pattern := range patterns {
		globPattern := filepath.Join(dir, pattern)
		matches, err := filepath.Glob(globPattern)
		if err != nil {
			return nil, fmt.Errorf("glob pattern %s: %w", globPattern, err)
		}
		files = append(files, matches...)
	}

	// Sort for deterministic order
	for i := 0; i < len(files)-1; i++ {
		for j := i + 1; j < len(files); j++ {
			if files[i] > files[j] {
				files[i], files[j] = files[j], files[i]
			}
		}
	}
	return files, nil
}

func processBatchFiles(files []string, outputBase string, workerCount int) []BatchResult {
	results := make([]BatchResult, len(files))
	var wg sync.WaitGroup
	jobs := make(chan int, len(files))

	// Pre-allocate result slots
	for i := range results {
		results[i] = BatchResult{InputPath: files[i]}
	}

	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				processFile(files[idx], outputBase, &results[idx])
			}
		}()
	}

	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	return results
}

func processFile(inputPath string, outputBase string, result *BatchResult) {
	start := time.Now()
	result.InputPath = inputPath

	// Create per-file output directory
	baseName := filepath.Base(inputPath)
	nameWithoutExt := baseName[:len(baseName)-len(filepath.Ext(baseName))]
	fileOutputDir := filepath.Join(outputBase, nameWithoutExt)
	if err := os.MkdirAll(fileOutputDir, 0755); err != nil {
		result.Success = false
		result.Error = fmt.Sprintf("failed to create output directory: %v", err)
		result.Duration = time.Since(start)
		return
	}
	result.OutputDir = fileOutputDir

	// Parse file
	ext := filepath.Ext(inputPath)
	var fields []parser.Field
	var parseErrs *parser.ParseErrors

	if ext == ".yaml" || ext == ".yml" {
		fields, parseErrs = parser.ParseYAMLFile(inputPath)
	} else {
		fields, parseErrs = parser.ParseJSONFile(inputPath)
	}

	if parseErrs.HasErrors() {
		result.Success = false
		result.Error = fmt.Sprintf("parse error: %s", parseErrs.Error())
		result.Duration = time.Since(start)
		return
	}

	if len(fields) == 0 {
		result.Success = false
		result.Error = "no fields found"
		result.Duration = time.Since(start)
		return
	}

	result.FieldCount = len(fields)

	// Map
	mappings, mapErr := mapper.MapBatch(fields)
	if mapErr != nil {
		result.Success = false
		result.Error = fmt.Sprintf("mapping error: %v", mapErr)
		result.Duration = time.Since(start)
		return
	}

	result.MappedCount = len(mappings)

	// Generate outputs
	md, err := contract.GenerateMarkdown(mappings)
	if err == nil {
		os.WriteFile(filepath.Join(fileOutputDir, "contract.md"), []byte(md), 0644)
	}
	schema, err := contract.GenerateJSONSchema(mappings)
	if err == nil {
		os.WriteFile(filepath.Join(fileOutputDir, "contract.schema.json"), []byte(schema), 0644)
	}
	html, err := contract.GeneratePrintableHTML(mappings, contract.PrintableOptions{})
	if err == nil {
		os.WriteFile(filepath.Join(fileOutputDir, "contract.html"), []byte(html), 0644)
	}

	result.Success = true
	result.Duration = time.Since(start)
}

func buildBatchSummary(results []BatchResult) BatchSummary {
	var summary BatchSummary
	summary.TotalFiles = len(results)

	for _, r := range results {
		if r.Success {
			summary.SuccessCount++
			summary.TotalFields += r.FieldCount
			summary.TotalMapped += r.MappedCount
			summary.TotalUnmapped += r.FieldCount - r.MappedCount
		} else {
			summary.FailureCount++
			summary.FailureFiles = append(summary.FailureFiles, r.InputPath+": "+r.Error)
		}
		summary.TotalDuration += r.Duration
	}
	return summary
}

func generateBatchZip(sourceDir string, zipPath string) error {
	zipFile, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = relPath
		header.Method = zip.Deflate

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		_, err = writer.Write(data)
		return err
	})
}

func printBatchSummary(summary BatchSummary) {
	fmt.Printf("\n=== Batch Processing Summary ===\n")
	fmt.Printf("Total files: %d\n", summary.TotalFiles)
	fmt.Printf("Succeeded:  %d\n", summary.SuccessCount)
	fmt.Printf("Failed:     %d\n", summary.FailureCount)
	fmt.Printf("Total fields: %d (mapped: %d, unmapped: %d)\n",
		summary.TotalFields, summary.TotalMapped, summary.TotalUnmapped)
	fmt.Printf("Total duration: %v\n", summary.TotalDuration)
	if len(summary.FailureFiles) > 0 {
		fmt.Printf("\nFailed files:\n")
		for _, f := range summary.FailureFiles {
			fmt.Printf("  - %s\n", f)
		}
	}
}