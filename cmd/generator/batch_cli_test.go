package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScanBatchDir(t *testing.T) {
	// Create temp directory with test files
	tmpDir := t.TempDir()

	// Create test YAML files
	testFiles := []string{
		"lis_field.yaml",
		"pacs_field.yaml",
		"another.yaml",
	}
	for _, name := range testFiles {
		path := filepath.Join(tmpDir, name)
		if err := os.WriteFile(path, []byte("fields:\n  - name: test\n    type: string\n"), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}
	}

	// Create test JSON file
	jsonPath := filepath.Join(tmpDir, "test.json")
	if err := os.WriteFile(jsonPath, []byte(`{"fields":[]}`), 0644); err != nil {
		t.Fatalf("failed to write test json: %v", err)
	}

	// Create a non-matching file (should be ignored)
	if err := os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("readme"), 0644); err != nil {
		t.Fatalf("failed to write txt file: %v", err)
	}

	files, err := scanBatchDir(tmpDir)
	if err != nil {
		t.Fatalf("scanBatchDir failed: %v", err)
	}

	if len(files) != 4 {
		t.Errorf("expected 4 files, got %d", len(files))
	}
}

func TestScanBatchDirEmpty(t *testing.T) {
	tmpDir := t.TempDir()
	files, err := scanBatchDir(tmpDir)
	if err != nil {
		t.Fatalf("scanBatchDir failed: %v", err)
	}
	if len(files) != 0 {
		t.Errorf("expected 0 files for empty dir, got %d", len(files))
	}
}

func TestScanBatchDirNested(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}

	// File in subdirectory should NOT be picked up (scanBatchDir only scans top-level)
	if err := os.WriteFile(filepath.Join(subDir, "nested.yaml"), []byte("fields:\n  - name: test\n"), 0644); err != nil {
		t.Fatalf("failed to write nested file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "top.yaml"), []byte("fields:\n  - name: test\n"), 0644); err != nil {
		t.Fatalf("failed to write top file: %v", err)
	}

	files, err := scanBatchDir(tmpDir)
	if err != nil {
		t.Fatalf("scanBatchDir failed: %v", err)
	}
	if len(files) != 1 {
		t.Errorf("expected 1 top-level file, got %d", len(files))
	}
}

func TestBuildBatchSummaryAllSuccess(t *testing.T) {
	results := []BatchResult{
		{InputPath: "a.yaml", Success: true, FieldCount: 10, MappedCount: 9},
		{InputPath: "b.yaml", Success: true, FieldCount: 5, MappedCount: 5},
	}
	summary := buildBatchSummary(results)

	if summary.TotalFiles != 2 {
		t.Errorf("TotalFiles: expected 2, got %d", summary.TotalFiles)
	}
	if summary.SuccessCount != 2 {
		t.Errorf("SuccessCount: expected 2, got %d", summary.SuccessCount)
	}
	if summary.FailureCount != 0 {
		t.Errorf("FailureCount: expected 0, got %d", summary.FailureCount)
	}
	if summary.TotalFields != 15 {
		t.Errorf("TotalFields: expected 15, got %d", summary.TotalFields)
	}
	if summary.TotalMapped != 14 {
		t.Errorf("TotalMapped: expected 14, got %d", summary.TotalMapped)
	}
	if len(summary.FailureFiles) != 0 {
		t.Errorf("FailureFiles: expected empty, got %v", summary.FailureFiles)
	}
}

func TestBuildBatchSummaryPartialFailure(t *testing.T) {
	results := []BatchResult{
		{InputPath: "a.yaml", Success: true, FieldCount: 10, MappedCount: 9},
		{InputPath: "b.yaml", Success: false, Error: "parse error: unexpected token"},
		{InputPath: "c.yaml", Success: true, FieldCount: 5, MappedCount: 5},
	}
	summary := buildBatchSummary(results)

	if summary.TotalFiles != 3 {
		t.Errorf("TotalFiles: expected 3, got %d", summary.TotalFiles)
	}
	if summary.SuccessCount != 2 {
		t.Errorf("SuccessCount: expected 2, got %d", summary.SuccessCount)
	}
	if summary.FailureCount != 1 {
		t.Errorf("FailureCount: expected 1, got %d", summary.FailureCount)
	}
	if summary.TotalFields != 15 {
		t.Errorf("TotalFields: expected 15, got %d", summary.TotalFields)
	}
	if len(summary.FailureFiles) != 1 {
		t.Errorf("FailureFiles: expected 1 entry, got %d", len(summary.FailureFiles))
	}
	if summary.FailureFiles[0] != "b.yaml: parse error: unexpected token" {
		t.Errorf("unexpected failure file: %s", summary.FailureFiles[0])
	}
}

func TestBuildBatchSummaryAllFailure(t *testing.T) {
	results := []BatchResult{
		{InputPath: "a.yaml", Success: false, Error: "no fields found"},
		{InputPath: "b.yaml", Success: false, Error: "mapping error"},
	}
	summary := buildBatchSummary(results)

	if summary.TotalFiles != 2 {
		t.Errorf("TotalFiles: expected 2, got %d", summary.TotalFiles)
	}
	if summary.SuccessCount != 0 {
		t.Errorf("SuccessCount: expected 0, got %d", summary.SuccessCount)
	}
	if summary.FailureCount != 2 {
		t.Errorf("FailureCount: expected 2, got %d", summary.FailureCount)
	}
	if summary.TotalFields != 0 {
		t.Errorf("TotalFields: expected 0, got %d", summary.TotalFields)
	}
}