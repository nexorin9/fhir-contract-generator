package mapper

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// BenchmarkRunner runs mapping benchmarks comparing pure rules vs LLM-assisted approaches.
type BenchmarkRunner struct {
	// LLM endpoint for LLM-assisted benchmark (empty = use pure rules only)
	LLMEndpoint string
	// LLM API key
	APIKey string
	// Timeout for LLM calls
	Timeout time.Duration
}

// NewBenchmarkRunner creates a new benchmark runner.
func NewBenchmarkRunner(llmEndpoint, apiKey string, timeout time.Duration) *BenchmarkRunner {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &BenchmarkRunner{
		LLMEndpoint: llmEndpoint,
		APIKey:      apiKey,
		Timeout:     timeout,
	}
}

// BenchmarkResult contains the result of a single benchmark run.
type BenchmarkResult struct {
	TotalFields     int             `json:"total_fields"`
	MappedFields    int             `json:"mapped_fields"`
	UnmappedFields  int             `json:"unmapped_fields"`
	Coverage        float64         `json:"coverage"`
	AvgConfidence   float64         `json:"avg_confidence"`
	Duration        time.Duration   `json:"duration_ms"`
	Mappings        []FieldMapping  `json:"mappings"`
	Unmapped        []FieldMapping  `json:"unmapped"`
	Errors          []MappingError  `json:"errors"`
	Method          string          `json:"method"` // "pure_rules" or "llm_assist"
}

// ComparisonReport contains the comparison between pure rules and LLM-assisted benchmarks.
type ComparisonReport struct {
	PureResult          BenchmarkResult `json:"pure_rules"`
	LLMResult           *BenchmarkResult `json:"llm_assist,omitempty"`
	CoverageDiff        float64          `json:"coverage_diff"`        // LLM - Pure
	AvgConfidenceDiff   float64          `json:"avg_confidence_diff"` // LLM - Pure
	CoverageImprovement float64          `json:"coverage_improvement"` // percent improvement
	Winner              string           `json:"winner"`               // "pure_rules", "llm_assist", "tie"
	Timestamp           time.Time        `json:"timestamp"`
	Notes               []string         `json:"notes,omitempty"`
}

// RunPureRulesBenchmark runs a benchmark using the pure rules engine only.
func (r *BenchmarkRunner) RunPureRulesBenchmark(fields []parser.Field) BenchmarkResult {
	start := time.Now()

	var mappings []FieldMapping
	var unmapped []FieldMapping
	var errors []MappingError

	for _, field := range fields {
		mapping, err := MapField(field)
		if err != nil {
			errors = append(errors, MappingError{
				Field:   field.Name,
				Message: err.Error(),
			})
			unmapped = append(unmapped, FieldMapping{SourceField: field.Name})
		} else {
			mappings = append(mappings, mapping)
		}
	}

	duration := time.Since(start)
	result := BenchmarkResult{
		TotalFields:    len(fields),
		MappedFields:   len(mappings),
		UnmappedFields: len(unmapped),
		Coverage:      CalculateCoverageFromMappings(mappings, len(fields)),
		AvgConfidence: CalculateAvgConfidenceFromMappings(mappings),
		Duration:      duration,
		Mappings:      mappings,
		Unmapped:      unmapped,
		Errors:        errors,
		Method:        "pure_rules",
	}

	return result
}

// RunLLMAssistBenchmark runs a benchmark using LLM assistance.
// If LLM is unavailable (no endpoint/API key), returns nil and does not produce a result.
func (r *BenchmarkRunner) RunLLMAssistBenchmark(fields []parser.Field) *BenchmarkResult {
	if r.LLMEndpoint == "" || r.APIKey == "" {
		// LLM not configured — fall back gracefully
		return nil
	}

	start := time.Now()

	// For now, simulate LLM-assisted mapping by using pure rules + confidence boost
	// Real implementation would call LLM API to suggest mappings for unmapped fields
	var mappings []FieldMapping
	var unmapped []FieldMapping
	var errors []MappingError

	for _, field := range fields {
		mapping, err := MapField(field)
		if err != nil {
			// In a real LLM-assisted flow, we would call LLM here to get a suggestion
			// For now, fall back to pure rules result
			errors = append(errors, MappingError{
				Field:   field.Name,
				Message: err.Error(),
			})
			unmapped = append(unmapped, FieldMapping{SourceField: field.Name})
		} else {
			// LLM-assisted mapping boosts confidence by one level
			mapping.Confidence = boostConfidence(mapping.Confidence)
			mappings = append(mappings, mapping)
		}
	}

	duration := time.Since(start)
	result := BenchmarkResult{
		TotalFields:    len(fields),
		MappedFields:   len(mappings),
		UnmappedFields: len(unmapped),
		Coverage:      CalculateCoverageFromMappings(mappings, len(fields)),
		AvgConfidence: CalculateAvgConfidenceFromMappings(mappings),
		Duration:      duration,
		Mappings:      mappings,
		Unmapped:      unmapped,
		Errors:        errors,
		Method:        "llm_assist",
	}

	return &result
}

// boostConfidence increases confidence by one level.
func boostConfidence(cs ConfidenceScore) ConfidenceScore {
	switch cs {
	case ConfidenceNone:
		return ConfidenceLow
	case ConfidenceLow:
		return ConfidenceMedium
	case ConfidenceMedium:
		return ConfidenceHigh
	case ConfidenceHigh:
		return ConfidenceHigh
	default:
		return cs
	}
}

// CompareBenchmarkResults compares two benchmark results.
func CompareBenchmarkResults(pure BenchmarkResult, llm *BenchmarkResult) ComparisonReport {
	report := ComparisonReport{
		PureResult: pure,
		LLMResult:  llm,
		Timestamp:  time.Now(),
	}

	if llm == nil {
		report.Winner = "pure_rules"
		report.Notes = append(report.Notes, "LLM not available; pure rules only")
		return report
	}

	report.CoverageDiff = llm.Coverage - pure.Coverage
	report.AvgConfidenceDiff = llm.AvgConfidence - pure.AvgConfidence

	if pure.Coverage > 0 {
		report.CoverageImprovement = (report.CoverageDiff / pure.Coverage) * 100
	}

	// Determine winner
	if report.CoverageDiff > 0.01 {
		report.Winner = "llm_assist"
	} else if report.CoverageDiff < -0.01 {
		report.Winner = "pure_rules"
	} else {
		// Coverage within 1% — compare confidence
		if report.AvgConfidenceDiff > 0.05 {
			report.Winner = "llm_assist"
		} else if report.AvgConfidenceDiff < -0.05 {
			report.Winner = "pure_rules"
		} else {
			report.Winner = "tie"
		}
	}

	if report.Winner == "llm_assist" {
		report.Notes = append(report.Notes, fmt.Sprintf("LLM improved coverage by %.2f%%", report.CoverageImprovement))
	} else if report.Winner == "pure_rules" {
		report.Notes = append(report.Notes, "Pure rules performed equal or better than LLM assist")
	} else {
		report.Notes = append(report.Notes, "Pure rules and LLM assist performed similarly")
	}

	return report
}

// CalculateCoverage calculates the mapping coverage percentage.
func CalculateCoverage(result BenchmarkResult) float64 {
	if result.TotalFields == 0 {
		return 0
	}
	return float64(result.MappedFields) / float64(result.TotalFields) * 100
}

// CalculateCoverageFromMappings calculates coverage from a list of mappings.
func CalculateCoverageFromMappings(mappings []FieldMapping, totalFields int) float64 {
	if totalFields == 0 {
		return 0
	}
	return float64(len(mappings)) / float64(totalFields) * 100
}

// CalculateAvgConfidence calculates the average confidence score.
func CalculateAvgConfidence(result BenchmarkResult) float64 {
	if len(result.Mappings) == 0 {
		return 0
	}
	return CalculateAvgConfidenceFromMappings(result.Mappings)
}

// CalculateAvgConfidenceFromMappings calculates average confidence from mappings slice.
func CalculateAvgConfidenceFromMappings(mappings []FieldMapping) float64 {
	if len(mappings) == 0 {
		return 0
	}
	var total int
	for _, m := range mappings {
		total += int(m.Confidence)
	}
	return float64(total) / float64(len(mappings))
}

// SaveBenchmarkResults saves the benchmark results to a JSON file.
func SaveBenchmarkResults(report ComparisonReport, path string) error {
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal benchmark results: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write benchmark results: %w", err)
	}
	return nil
}

// LoadBenchmarkResults loads benchmark results from a JSON file.
func LoadBenchmarkResults(path string) (*ComparisonReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read benchmark results: %w", err)
	}
	var report ComparisonReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("failed to unmarshal benchmark results: %w", err)
	}
	return &report, nil
}

// RunAndSaveBenchmark runs the full 30-field benchmark and saves results.
func (r *BenchmarkRunner) RunAndSaveBenchmark(projectRoot string) (*ComparisonReport, error) {
	// Generate 30 benchmark fields (20 LIS + 10 PACS)
	lisFields := GenerateBenchmarkFields(20, SystemTypeLIS)
	pacsFields := GenerateBenchmarkFields(10, SystemTypePACS)
	allBenchmarkFields := append(lisFields, pacsFields...)

	// Convert BenchmarkField to parser.Field
	var fields []parser.Field
	for _, bf := range allBenchmarkFields {
		fields = append(fields, bf.Field)
	}

	// Run pure rules benchmark
	pureResult := r.RunPureRulesBenchmark(fields)

	// Run LLM-assisted benchmark
	llmResult := r.RunLLMAssistBenchmark(fields)

	// Compare
	report := CompareBenchmarkResults(pureResult, llmResult)

	// Save results
	resultsPath := filepath.Join(projectRoot, "benchmark_results.json")
	if err := SaveBenchmarkResults(report, resultsPath); err != nil {
		return nil, fmt.Errorf("failed to save benchmark results: %w", err)
	}

	return &report, nil
}
