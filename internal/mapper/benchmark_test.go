package mapper

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestBenchmarkRunner_PureRules(t *testing.T) {
	runner := NewBenchmarkRunner("", "", 0)

	fields := []parser.Field{
		{Name: "test_code", Type: "string", Description: "LIS test code"},
		{Name: "result_value", Type: "string", Description: "LIS result value"},
		{Name: "status", Type: "string", Description: "Observation status"},
		{Name: "unknown_field", Type: "string", Description: "Unknown field"},
		{Name: "patient_id", Type: "string", Description: "Patient ID"},
	}

	result := runner.RunPureRulesBenchmark(fields)

	if result.TotalFields != 5 {
		t.Errorf("expected TotalFields=5, got %d", result.TotalFields)
	}
	if result.MappedFields < 0 {
		t.Errorf("MappedFields should be >= 0, got %d", result.MappedFields)
	}
	if result.Method != "pure_rules" {
		t.Errorf("expected method=pure_rules, got %s", result.Method)
	}
	if result.Duration < 0 {
		t.Errorf("Duration should be >= 0, got %v", result.Duration)
	}
}

func TestBenchmarkRunner_LLMAssist_NoEndpoint(t *testing.T) {
	runner := NewBenchmarkRunner("", "", 0)

	fields := []parser.Field{
		{Name: "test_code", Type: "string", Description: "LIS test code"},
	}

	result := runner.RunLLMAssistBenchmark(fields)

	// Should return nil when no LLM endpoint is configured
	if result != nil {
		t.Errorf("expected nil result when LLM not configured, got %+v", result)
	}
}

func TestBenchmarkRunner_LLMAssist_WithEndpoint(t *testing.T) {
	runner := NewBenchmarkRunner("https://api.openai.com/v1", "fake-key", 30*time.Second)

	fields := []parser.Field{
		{Name: "test_code", Type: "string", Description: "LIS test code"},
		{Name: "result_value", Type: "string", Description: "LIS result value"},
	}

	result := runner.RunLLMAssistBenchmark(fields)

	if result == nil {
		t.Fatalf("expected non-nil result when LLM is configured")
	}
	if result.Method != "llm_assist" {
		t.Errorf("expected method=llm_assist, got %s", result.Method)
	}
	if result.TotalFields != 2 {
		t.Errorf("expected TotalFields=2, got %d", result.TotalFields)
	}
}

func TestCompareBenchmarkResults_Tie(t *testing.T) {
	pure := BenchmarkResult{
		TotalFields:  10,
		MappedFields: 8,
		Coverage:     80.0,
		AvgConfidence: 2.5,
		Mappings:     []FieldMapping{},
	}
	llm := &BenchmarkResult{
		TotalFields:    10,
		MappedFields:   8,
		Coverage:       80.0,
		AvgConfidence: 2.5,
		Mappings:       []FieldMapping{},
	}

	report := CompareBenchmarkResults(pure, llm)

	if report.Winner != "tie" {
		t.Errorf("expected winner=tie, got %s", report.Winner)
	}
	if report.CoverageDiff != 0 {
		t.Errorf("expected CoverageDiff=0, got %.2f", report.CoverageDiff)
	}
}

func TestCompareBenchmarkResults_LLMWins(t *testing.T) {
	pure := BenchmarkResult{
		TotalFields:    10,
		MappedFields:   6,
		Coverage:       60.0,
		AvgConfidence: 2.0,
		Mappings:       []FieldMapping{},
	}
	llm := &BenchmarkResult{
		TotalFields:    10,
		MappedFields:   9,
		Coverage:       90.0,
		AvgConfidence: 2.8,
		Mappings:       []FieldMapping{},
	}

	report := CompareBenchmarkResults(pure, llm)

	if report.Winner != "llm_assist" {
		t.Errorf("expected winner=llm_assist, got %s", report.Winner)
	}
	if report.CoverageDiff != 30.0 {
		t.Errorf("expected CoverageDiff=30.0, got %.2f", report.CoverageDiff)
	}
}

func TestCompareBenchmarkResults_PureRulesWins(t *testing.T) {
	pure := BenchmarkResult{
		TotalFields:    10,
		MappedFields:   9,
		Coverage:       90.0,
		AvgConfidence: 2.8,
		Mappings:       []FieldMapping{},
	}
	llm := &BenchmarkResult{
		TotalFields:    10,
		MappedFields:   6,
		Coverage:       60.0,
		AvgConfidence: 2.0,
		Mappings:       []FieldMapping{},
	}

	report := CompareBenchmarkResults(pure, llm)

	if report.Winner != "pure_rules" {
		t.Errorf("expected winner=pure_rules, got %s", report.Winner)
	}
	if report.CoverageDiff != -30.0 {
		t.Errorf("expected CoverageDiff=-30.0, got %.2f", report.CoverageDiff)
	}
}

func TestCompareBenchmarkResults_LLMNil(t *testing.T) {
	pure := BenchmarkResult{
		TotalFields: 10,
		MappedFields: 8,
		Coverage:     80.0,
		Mappings:     []FieldMapping{},
	}

	report := CompareBenchmarkResults(pure, nil)

	if report.Winner != "pure_rules" {
		t.Errorf("expected winner=pure_rules when LLM is nil, got %s", report.Winner)
	}
	if len(report.Notes) == 0 {
		t.Errorf("expected notes about LLM not available")
	}
}

func TestCalculateCoverage(t *testing.T) {
	result := BenchmarkResult{TotalFields: 10, MappedFields: 8}
	coverage := CalculateCoverage(result)
	if coverage != 80.0 {
		t.Errorf("expected coverage=80.0, got %.2f", coverage)
	}
}

func TestCalculateCoverage_ZeroFields(t *testing.T) {
	result := BenchmarkResult{TotalFields: 0, MappedFields: 0}
	coverage := CalculateCoverage(result)
	if coverage != 0 {
		t.Errorf("expected coverage=0 for zero fields, got %.2f", coverage)
	}
}

func TestCalculateAvgConfidence(t *testing.T) {
	mappings := []FieldMapping{
		{Confidence: ConfidenceHigh},
		{Confidence: ConfidenceHigh},
		{Confidence: ConfidenceMedium},
		{Confidence: ConfidenceLow},
	}
	result := BenchmarkResult{Mappings: mappings}
	avg := CalculateAvgConfidence(result)
	// (3+3+2+1)/4 = 2.25
	if avg != 2.25 {
		t.Errorf("expected avg confidence=2.25, got %.2f", avg)
	}
}

func TestCalculateAvgConfidence_EmptyMappings(t *testing.T) {
	result := BenchmarkResult{Mappings: []FieldMapping{}}
	avg := CalculateAvgConfidence(result)
	if avg != 0 {
		t.Errorf("expected avg=0 for empty mappings, got %.2f", avg)
	}
}

func TestSaveAndLoadBenchmarkResults(t *testing.T) {
	pure := BenchmarkResult{
		TotalFields:  10,
		MappedFields: 8,
		Coverage:     80.0,
		Mappings:     []FieldMapping{},
	}
	report := CompareBenchmarkResults(pure, nil)

	tmpDir := t.TempDir()
	tmpPath := filepath.Join(tmpDir, "benchmark_results.json")

	err := SaveBenchmarkResults(report, tmpPath)
	if err != nil {
		t.Fatalf("SaveBenchmarkResults failed: %v", err)
	}

	loaded, err := LoadBenchmarkResults(tmpPath)
	if err != nil {
		t.Fatalf("LoadBenchmarkResults failed: %v", err)
	}
	if loaded.PureResult.TotalFields != 10 {
		t.Errorf("loaded TotalFields=10, got %d", loaded.PureResult.TotalFields)
	}
	if loaded.PureResult.Coverage != 80.0 {
		t.Errorf("loaded Coverage=80.0, got %.2f", loaded.PureResult.Coverage)
	}
}

func TestBoostConfidence(t *testing.T) {
	tests := []struct {
		input    ConfidenceScore
		expected ConfidenceScore
	}{
		{ConfidenceNone, ConfidenceLow},
		{ConfidenceLow, ConfidenceMedium},
		{ConfidenceMedium, ConfidenceHigh},
		{ConfidenceHigh, ConfidenceHigh},
	}

	for _, tc := range tests {
		got := boostConfidence(tc.input)
		if got != tc.expected {
			t.Errorf("boostConfidence(%v): expected %v, got %v", tc.input, tc.expected, got)
		}
	}
}

func TestNewBenchmarkRunner(t *testing.T) {
	runner := NewBenchmarkRunner("https://api.example.com", "test-key", 10*time.Second)
	if runner.LLMEndpoint != "https://api.example.com" {
		t.Errorf("expected endpoint, got %s", runner.LLMEndpoint)
	}
	if runner.APIKey != "test-key" {
		t.Errorf("expected API key, got %s", runner.APIKey)
	}
	if runner.Timeout != 10*time.Second {
		t.Errorf("expected timeout 10s, got %v", runner.Timeout)
	}
}

func TestNewBenchmarkRunner_DefaultTimeout(t *testing.T) {
	runner := NewBenchmarkRunner("", "", 0)
	if runner.Timeout != 30*time.Second {
		t.Errorf("expected default timeout 30s, got %v", runner.Timeout)
	}
}

func TestCalculateCoverageFromMappings(t *testing.T) {
	mappings := []FieldMapping{{SourceField: "f1"}, {SourceField: "f2"}}
	cov := CalculateCoverageFromMappings(mappings, 4)
	if cov != 50.0 {
		t.Errorf("expected 50.0, got %.2f", cov)
	}
}

func TestCalculateAvgConfidenceFromMappings(t *testing.T) {
	mappings := []FieldMapping{
		{Confidence: ConfidenceHigh},
		{Confidence: ConfidenceMedium},
	}
	avg := CalculateAvgConfidenceFromMappings(mappings)
	// (3+2)/2 = 2.5
	if avg != 2.5 {
		t.Errorf("expected 2.5, got %.2f", avg)
	}
}

func TestBenchmarkRunner_Integration(t *testing.T) {
	runner := NewBenchmarkRunner("", "", 0)

	// Use actual generated benchmark fields
	lisFields := GenerateBenchmarkFields(10, SystemTypeLIS)
	var fields []parser.Field
	for _, bf := range lisFields {
		fields = append(fields, bf.Field)
	}

	result := runner.RunPureRulesBenchmark(fields)

	if result.TotalFields != 10 {
		t.Errorf("expected TotalFields=10, got %d", result.TotalFields)
	}
	if result.MappedFields < 0 {
		t.Errorf("MappedFields should be >= 0, got %d", result.MappedFields)
	}
	if result.Duration < 0 {
		t.Errorf("Duration should be >= 0, got %v", result.Duration)
	}

	// Verify coverage is calculable
	cov := CalculateCoverage(result)
	if cov < 0 || cov > 100 {
		t.Errorf("Coverage should be 0-100, got %.2f", cov)
	}
}

func TestSaveBenchmarkResults_FileError(t *testing.T) {
	report := ComparisonReport{}
	// Use an invalid path (empty string)
	err := SaveBenchmarkResults(report, "")
	if err == nil {
		t.Errorf("expected error for invalid path")
	}
}

func TestLoadBenchmarkResults_FileNotFound(t *testing.T) {
	_, err := LoadBenchmarkResults("/nonexistent/path/benchmark_results.json")
	if err == nil {
		t.Errorf("expected error for nonexistent file")
	}
}
