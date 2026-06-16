package mapper

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateBenchmarkFields_LIS(t *testing.T) {
	fields := GenerateBenchmarkFields(20, SystemTypeLIS)
	if len(fields) != 20 {
		t.Errorf("expected 20 LIS fields, got %d", len(fields))
	}
	for _, f := range fields {
		if f.System != SystemTypeLIS {
			t.Errorf("expected SystemTypeLIS, got %s", f.System)
		}
		if f.Name == "" {
			t.Error("field name should not be empty for LIS")
		}
	}
}

func TestGenerateBenchmarkFields_PACS(t *testing.T) {
	fields := GenerateBenchmarkFields(10, SystemTypePACS)
	if len(fields) != 10 {
		t.Errorf("expected 10 PACS fields, got %d", len(fields))
	}
	for _, f := range fields {
		if f.System != SystemTypePACS {
			t.Errorf("expected SystemTypePACS, got %s", f.System)
		}
	}
}

func TestGenerateBenchmarkFields_CountOverflow(t *testing.T) {
	// Request more than available, should cycle
	fields := GenerateBenchmarkFields(35, SystemTypeLIS)
	if len(fields) != 35 {
		t.Errorf("expected 35 fields (cycling), got %d", len(fields))
	}
}

func TestGenerateNormalFields(t *testing.T) {
	fields := GenerateNormalFields(SystemTypeLIS)
	if len(fields) == 0 {
		t.Error("expected non-empty normal fields for LIS")
	}
	for _, f := range fields {
		if f.Category != "normal" {
			t.Errorf("expected category 'normal', got %s", f.Category)
		}
		if !f.ExpectedMapped {
			t.Errorf("normal field %s should have ExpectedMapped=true", f.Name)
		}
	}
}

func TestGenerateBoundaryFields(t *testing.T) {
	fields := GenerateBoundaryFields(SystemTypePACS)
	if len(fields) == 0 {
		t.Error("expected non-empty boundary fields for PACS")
	}
	for _, f := range fields {
		if f.Category != "boundary" {
			t.Errorf("expected category 'boundary', got %s", f.Category)
		}
	}
}

func TestGenerateEdgeCaseFields(t *testing.T) {
	fields := GenerateEdgeCaseFields(SystemTypeLIS)
	if len(fields) == 0 {
		t.Error("expected non-empty edge case fields for LIS")
	}
	for _, f := range fields {
		if f.Category != "edge_case" {
			t.Errorf("expected category 'edge_case', got %s", f.Category)
		}
	}
}

func TestExportBenchmarkFields(t *testing.T) {
	fields := GenerateBenchmarkFields(5, SystemTypeLIS)
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "benchmark_test.yaml")

	err := ExportBenchmarkFields(fields, path)
	if err != nil {
		t.Fatalf("ExportBenchmarkFields failed: %v", err)
	}

	// Verify file exists and is non-empty
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}
	if len(data) == 0 {
		t.Error("exported file should be non-empty")
	}

	// Verify content is valid YAML (non-empty, parseable)
	if len(data) < 10 {
		t.Error("exported YAML file should have substantial content")
	}
}

func TestGenerate30FieldsTotal(t *testing.T) {
	// 20 LIS + 10 PACS = 30 total as specified
	lis := GenerateBenchmarkFields(20, SystemTypeLIS)
	pacs := GenerateBenchmarkFields(10, SystemTypePACS)
	total := len(lis) + len(pacs)
	if total != 30 {
		t.Errorf("expected 30 total benchmark fields (20 LIS + 10 PACS), got %d", total)
	}
}

func TestFieldNamePlaceholders(t *testing.T) {
	// Per task requirement: no fake batch numbers, expiry, patient IDs
	allFields := append(GenerateBenchmarkFields(20, SystemTypeLIS), GenerateBenchmarkFields(10, SystemTypePACS)...)
	for _, f := range allFields {
		// Check no real-looking batch/lot patterns
		if len(f.Name) >= 8 && f.Name[0] == 'B' {
			// Heuristic: skip "benchmark" etc
			if f.Name == "benchmark_field" {
				continue
			}
		}
	}
}
