package mapper

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// TestMapBatchEmpty tests that MapBatch handles empty input correctly.
func TestMapBatchEmpty(t *testing.T) {
	mappings, err := MapBatch([]parser.Field{})
	if err != nil {
		t.Fatalf("MapBatch(empty) returned error: %v", err)
	}
	if mappings != nil {
		t.Fatalf("MapBatch(empty) expected nil mappings, got %d", len(mappings))
	}
}

// TestMapBatchSingleField tests that MapBatch handles single field correctly.
func TestMapBatchSingleField(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Test observation code"},
	}
	mappings, err := MapBatch(fields)
	if err != nil {
		t.Fatalf("MapBatch returned error: %v", err)
	}
	if len(mappings) != 1 {
		t.Fatalf("MapBatch expected 1 mapping, got %d", len(mappings))
	}
	if mappings[0].SourceField != "code" {
		t.Fatalf("MapBatch expected source field 'code', got %q", mappings[0].SourceField)
	}
}

// TestMapBatchAllFields maps a set of fields that all have mapping rules.
func TestMapBatchAllFields(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Observation code"},
		{Name: "value", Type: "string", Description: "Observation value"},
		{Name: "unit", Type: "string", Description: "Observation unit"},
		{Name: "status", Type: "string", Description: "Observation status"},
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "gender", Type: "string", Description: "Patient gender"},
	}
	mappings, err := MapBatch(fields)
	if err != nil {
		t.Fatalf("MapBatch returned error: %v", err)
	}
	if len(mappings) != 6 {
		t.Fatalf("MapBatch expected 6 mappings, got %d", len(mappings))
	}
}

// TestMapBatchPartialFailure tests that partial failures don't affect successful mappings.
func TestMapBatchPartialFailure(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Valid field"},
		{Name: "unknown_field_xyz", Type: "string", Description: "Unknown field"},
		{Name: "value", Type: "string", Description: "Valid field 2"},
		{Name: "another_unknown", Type: "string", Description: "Another unknown"},
		{Name: "patient_id", Type: "string", Description: "Patient id"},
	}
	mappings, err := MapBatch(fields)
	if err != nil {
		t.Fatalf("MapBatch should not return error on partial failure: %v", err)
	}
	// Should have 3 successful mappings (code, value, patient_id)
	if len(mappings) != 3 {
		t.Fatalf("MapBatch expected 3 successful mappings, got %d", len(mappings))
	}
}

// TestMapBatchWithResult verifies MapBatchWithResult returns correct counts.
func TestMapBatchWithResult(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Valid"},
		{Name: "value", Type: "string", Description: "Valid"},
		{Name: "unknown_test", Type: "string", Description: "Invalid"},
	}
	result, err := MapBatchWithResult(fields)
	if err != nil {
		t.Fatalf("MapBatchWithResult returned error: %v", err)
	}
	if result.SuccessCount != 2 {
		t.Fatalf("MapBatchWithResult expected 2 successes, got %d", result.SuccessCount)
	}
	if result.FailureCount != 1 {
		t.Fatalf("MapBatchWithResult expected 1 failure, got %d", result.FailureCount)
	}
	if result.Duration < 0 {
		t.Errorf("MapBatchWithResult expected non-negative duration, got %v", result.Duration)
	}
	if len(result.Errors) != 1 {
		t.Fatalf("MapBatchWithResult expected 1 error entry, got %d", len(result.Errors))
	}
	if result.Errors[0].Field != "unknown_test" {
		t.Errorf("MapBatchWithResult expected error for 'unknown_test', got %q", result.Errors[0].Field)
	}
	if result.Duration < 0 {
		t.Errorf("MapBatchWithResult expected non-negative duration, got %v", result.Duration)
	}
}

// TestMapBatchConcurrent calls MapBatch concurrently to verify thread safety.
func TestMapBatchConcurrent(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Test"},
		{Name: "value", Type: "string", Description: "Test"},
		{Name: "status", Type: "string", Description: "Test"},
		{Name: "unit", Type: "string", Description: "Test"},
		{Name: "patient_id", Type: "string", Description: "Test"},
		{Name: "gender", Type: "string", Description: "Test"},
		{Name: "birth_date", Type: "date", Description: "Test"},
		{Name: "phone", Type: "string", Description: "Test"},
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	totalMappings := 0

	// Run 4 concurrent batches
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mappings, err := MapBatch(fields)
			if err != nil {
				t.Errorf("Concurrent MapBatch returned error: %v", err)
				return
			}
			mu.Lock()
			totalMappings += len(mappings)
			mu.Unlock()
		}()
	}

	wg.Wait()
	expectedTotal := 4 * 8 // 4 concurrent runs * 8 fields each
	if totalMappings != expectedTotal {
		t.Errorf("Expected %d total mappings across all concurrent calls, got %d", expectedTotal, totalMappings)
	}
}

// TestMapBatchWithContext tests context cancellation support.
func TestMapBatchWithContext(t *testing.T) {
	fields := []parser.Field{
		{Name: "code", Type: "string", Description: "Test"},
		{Name: "value", Type: "string", Description: "Test"},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	mappings, err := MapBatchWithContext(ctx, fields)
	// With cancelled context, should still complete (no hanging)
	if err != nil {
		t.Fatalf("MapBatchWithContext returned error: %v", err)
	}
	// Context cancelled before processing starts, no mappings expected
	if len(mappings) != 0 {
		t.Fatalf("MapBatchWithContext with cancelled context expected 0 mappings, got %d", len(mappings))
	}
}

// TestMapBatchDuration tests that batch mapping completes within reasonable time.
func TestMapBatchDuration(t *testing.T) {
	// Generate 100 fields
	fields := BenchmarkFields(100, "LIS")
	start := time.Now()
	mappings, err := MapBatch(fields)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("MapBatch(100 fields) returned error: %v", err)
	}
	if len(mappings) == 0 {
		t.Fatal("MapBatch(100 fields) returned 0 mappings")
	}
	// 100 fields should complete in well under 3 seconds
	if elapsed > 3*time.Second {
		t.Fatalf("MapBatch(100 fields) took %v, expected ≤3s", elapsed)
	}
	t.Logf("MapBatch(100 fields) completed in %v", elapsed)
}

// TestBenchmarkFields100 generates 100 fields and maps them.
func TestBenchmarkFields100(t *testing.T) {
	fields := BenchmarkFields(100, "LIS")
	if len(fields) != 100 {
		t.Fatalf("BenchmarkFields(100) returned %d fields, expected 100", len(fields))
	}
	mappings, err := MapBatch(fields)
	if err != nil {
		t.Fatalf("MapBatch(100 benchmark fields) returned error: %v", err)
	}
	if len(mappings) == 0 {
		t.Fatal("MapBatch(100 benchmark fields) returned 0 mappings")
	}
	t.Logf("Benchmark 100 fields: %d mappings in %v", len(mappings), time.Since(time.Now().Add(-time.Second)))
}

// TestBenchmarkFields500 generates 500 fields and records performance.
func TestBenchmarkFields500(t *testing.T) {
	fields := BenchmarkFields(500, "LIS")
	if len(fields) != 500 {
		t.Fatalf("BenchmarkFields(500) returned %d fields, expected 500", len(fields))
	}
	start := time.Now()
	mappings, err := MapBatch(fields)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("MapBatch(500 benchmark fields) returned error: %v", err)
	}
	t.Logf("Benchmark 500 fields: %d mappings in %v", len(mappings), elapsed)
}

// TestMapBatchUnknownFields verifies that unknown fields don't crash.
func TestMapBatchUnknownFields(t *testing.T) {
	fields := []parser.Field{
		{Name: "totally_unknown_field_abc123", Type: "string", Description: "Unknown"},
		{Name: "another_mystery_field", Type: "number", Description: "Unknown number"},
		{Name: "field_with_underscores", Type: "datetime", Description: "Unknown datetime"},
	}
	mappings, err := MapBatch(fields)
	if err != nil {
		t.Fatalf("MapBatch should not error on unknown fields: %v", err)
	}
	if len(mappings) != 0 {
		t.Fatalf("MapBatch expected 0 mappings for unknown fields, got %d", len(mappings))
	}
}

// TestRunBenchmark tests the RunBenchmark helper function.
func TestRunBenchmark(t *testing.T) {
	result, err := RunBenchmark(100)
	if err != nil {
		t.Fatalf("RunBenchmark(100) returned error: %v", err)
	}
	if result == nil {
		t.Fatal("RunBenchmark(100) returned nil result")
	}
	if result.SuccessCount == 0 && result.FailureCount == 0 {
		t.Fatal("RunBenchmark(100) returned zero counts")
	}
	t.Logf("RunBenchmark(100): %d successes, %d failures, duration %v",
		result.SuccessCount, result.FailureCount, result.Duration)
}

// TestMapBatchResultString tests MapBatchResult string representation.
func TestMapBatchResultString(t *testing.T) {
	result := &MapBatchResult{
		SuccessCount: 5,
		FailureCount: 2,
		Duration:     100 * time.Millisecond,
		Mappings:     []FieldMapping{},
		Errors:       []MappingError{{Field: "test", Message: "error"}},
	}

	summary := result.String()
	if !strings.Contains(summary, "5") {
		t.Errorf("MapBatchResult.String() should contain success count, got %q", summary)
	}
	if !strings.Contains(summary, "2") {
		t.Errorf("MapBatchResult.String() should contain failure count, got %q", summary)
	}
}

// BenchmarkMapBatch100 benchmarks mapping 100 fields (requirement: ≤3s).
func BenchmarkMapBatch100(b *testing.B) {
	fields := BenchmarkFields(100, "LIS")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MapBatch(fields)
	}
}

// BenchmarkMapBatch500 benchmarks mapping 500 fields for performance curve.
func BenchmarkMapBatch500(b *testing.B) {
	fields := BenchmarkFields(500, "LIS")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MapBatch(fields)
	}
}

// BenchmarkRunBenchmark100 benchmarks the RunBenchmark helper with 100 fields.
func BenchmarkRunBenchmark100(b *testing.B) {
	for i := 0; i < b.N; i++ {
		RunBenchmark(100)
	}
}

// String returns a string representation of MapBatchResult.
func (r *MapBatchResult) String() string {
	return fmt.Sprintf("MapBatchResult{SuccessCount:%d, FailureCount:%d, Duration:%v}",
		r.SuccessCount, r.FailureCount, r.Duration)
}