package storage

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSideBySideDiff_TwoDifferentRecords(t *testing.T) {
	db, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	rec1 := &ContractRecord{
		ID:         "cv-alpha-001",
		InputHash:   "aaaa1111",
		OutputHash:  "bbbb2222",
		Summary:     "版本A摘要",
		CreatedAt:   time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC),
	}
	rec2 := &ContractRecord{
		ID:         "cv-beta-002",
		InputHash:   "cccc3333",
		OutputHash:  "dddd4444",
		Summary:     "版本B摘要",
		CreatedAt:   time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC),
	}

	view := buildDiffView(rec1, rec2)

	if len(view.Lines) != 4 {
		t.Errorf("expected 4 diff lines, got %d", len(view.Lines))
	}
	if view.ID1 != rec1.ID {
		t.Errorf("expected ID1 %s, got %s", rec1.ID, view.ID1)
	}
	if view.ID2 != rec2.ID {
		t.Errorf("expected ID2 %s, got %s", rec2.ID, view.ID2)
	}
	// All fields differ, so first 3 should be modified
	for i, line := range view.Lines[:3] {
		if line.DiffType != DiffTypeModified {
			t.Errorf("line %d: expected DiffTypeModified, got %s", i+1, line.DiffType)
		}
	}
}

func TestSideBySideDiff_SameVersion(t *testing.T) {
	db, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	_, err = db.SideBySideDiff("same-id", "same-id")
	if err != ErrSameVersion {
		t.Errorf("expected ErrSameVersion, got %v", err)
	}
}

func TestSideBySideDiff_EmptyIDs(t *testing.T) {
	db, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	_, err = db.SideBySideDiff("", "some-id")
	if err != ErrInvalidID {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}

	_, err = db.SideBySideDiff("some-id", "")
	if err != ErrInvalidID {
		t.Errorf("expected ErrInvalidID, got %v", err)
	}
}

func TestSideBySideDiff_VersionNotFound(t *testing.T) {
	db, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	_, err = db.SideBySideDiff("nonexistent-a", "nonexistent-b")
	if err == nil {
		t.Fatal("expected error for nonexistent IDs")
	}
}

func TestGetChangeStatistics(t *testing.T) {
	view := DiffView{
		ID1:  "a",
		ID2:  "b",
		Lines: []DiffLine{
			{LineNumber: 1, Left: "x", Right: "y", DiffType: DiffTypeModified},
			{LineNumber: 2, Left: "", Right: "z", DiffType: DiffTypeAdded},
			{LineNumber: 3, Left: "w", Right: "", DiffType: DiffTypeDeleted},
			{LineNumber: 4, Left: "v", Right: "v", DiffType: DiffTypeUnchanged},
		},
	}

	stats := GetChangeStatistics(view)

	if stats.TotalFields != 4 {
		t.Errorf("expected TotalFields=4, got %d", stats.TotalFields)
	}
	if stats.Modified != 1 {
		t.Errorf("expected Modified=1, got %d", stats.Modified)
	}
	if stats.Added != 1 {
		t.Errorf("expected Added=1, got %d", stats.Added)
	}
	if stats.Deleted != 1 {
		t.Errorf("expected Deleted=1, got %d", stats.Deleted)
	}
	if stats.Unchanged != 1 {
		t.Errorf("expected Unchanged=1, got %d", stats.Unchanged)
	}
	if stats.ChangedPct != 75.0 {
		t.Errorf("expected ChangedPct=75.0, got %.2f", stats.ChangedPct)
	}
}

func TestGenerateDiffHTML(t *testing.T) {
	view := DiffView{
		ID1:  "cv-aaaa1111-bbbb2222",
		ID2:  "cv-cccc3333-dddd4444",
		Lines: []DiffLine{
			{LineNumber: 1, Left: "aaaa1111", Right: "cccc3333", DiffType: DiffTypeModified},
			{LineNumber: 2, Left: "bbbb2222", Right: "dddd4444", DiffType: DiffTypeModified},
			{LineNumber: 3, Left: "old summary", Right: "new summary", DiffType: DiffTypeModified},
			{LineNumber: 4, Left: "2024-01-01T10:00:00Z", Right: "2024-06-01T12:00:00Z", DiffType: DiffTypeModified},
		},
		Summary: "新增 0 / 删除 0 / 修改 4 / 不变 0 (变更率 100.0%)",
	}

	html, err := GenerateDiffHTML(view)
	if err != nil {
		t.Fatalf("GenerateDiffHTML failed: %v", err)
	}

	if html == "" {
		t.Fatal("expected non-empty HTML")
	}

	// Check key elements are present
	if !contains(html, "契约版本差异报告") {
		t.Error("HTML missing title")
	}
	if !contains(html, "cv-aaaa1111-bbbb2222") {
		t.Error("HTML missing ID1")
	}
	if !contains(html, "cv-cccc3333-dddd4444") {
		t.Error("HTML missing ID2")
	}
	if !contains(html, "输入Hash") {
		t.Error("HTML missing field label '输入Hash'")
	}
}

func TestGenerateDiffHTML_UnchangedFields(t *testing.T) {
	view := DiffView{
		ID1:  "cv-unchanged",
		ID2:  "cv-unchanged",
		Lines: []DiffLine{
			{LineNumber: 1, Left: "same-hash", Right: "same-hash", DiffType: DiffTypeUnchanged},
		},
		Summary: "不变",
	}

	html, err := GenerateDiffHTML(view)
	if err != nil {
		t.Fatalf("GenerateDiffHTML failed: %v", err)
	}

	if !contains(html, "unchanged") {
		t.Error("HTML should show unchanged marker")
	}
}

func TestExportDiffReport(t *testing.T) {
	view := DiffView{
		ID1:  "cv-export-test-a",
		ID2:  "cv-export-test-b",
		Lines: []DiffLine{
			{LineNumber: 1, Left: "aaa", Right: "bbb", DiffType: DiffTypeModified},
		},
		Summary: "修改 1",
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "diff_report.html")

	err := ExportDiffReport(view, outputPath)
	if err != nil {
		t.Fatalf("ExportDiffReport failed: %v", err)
	}

	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("failed to read exported file: %v", err)
	}

	if !contains(string(content), "契约版本差异报告") {
		t.Error("exported file missing expected content")
	}
}

func TestDiffLine_DiffTypeConstants(t *testing.T) {
	if DiffTypeAdded != "added" {
		t.Errorf("DiffTypeAdded = %q, want 'added'", DiffTypeAdded)
	}
	if DiffTypeDeleted != "deleted" {
		t.Errorf("DiffTypeDeleted = %q, want 'deleted'", DiffTypeDeleted)
	}
	if DiffTypeModified != "modified" {
		t.Errorf("DiffTypeModified = %q, want 'modified'", DiffTypeModified)
	}
	if DiffTypeUnchanged != "unchanged" {
		t.Errorf("DiffTypeUnchanged = %q, want 'unchanged'", DiffTypeUnchanged)
	}
}

func TestEscapeHTML(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"<div>", "&lt;div&gt;"},
		{"a & b", "a &amp; b"},
		{`quote "test"`, `quote &quot;test&quot;`},
		{"it's fine", "it&#39;s fine"},
	}

	for _, tc := range tests {
		got := escapeHTML(tc.input)
		if got != tc.expected {
			t.Errorf("escapeHTML(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestBuildDiffView_SummaryText(t *testing.T) {
	rec1 := &ContractRecord{
		ID:         "cv-rec1",
		InputHash:  "hash1",
		OutputHash: "hash2",
		Summary:    "",
		CreatedAt:  time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	rec2 := &ContractRecord{
		ID:         "cv-rec2",
		InputHash:  "hash1",
		OutputHash: "hash2",
		Summary:    "new summary",
		CreatedAt:  time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
	}

	view := buildDiffView(rec1, rec2)

	if view.Summary == "" {
		t.Error("expected non-empty summary")
	}
	// First two fields unchanged, last two modified
	if view.Lines[0].DiffType != DiffTypeUnchanged {
		t.Errorf("line 1 should be unchanged")
	}
	if view.Lines[3].DiffType != DiffTypeModified {
		t.Errorf("line 4 (created_at) should be modified since times differ")
	}
}

func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}