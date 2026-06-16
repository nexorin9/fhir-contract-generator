package mapper

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestClassifyUnmapped_Normal(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "unknown_field", Type: "string", Description: "Not in any rule"},
		{Name: "gender", Type: "code", Description: "Gender code"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
		{SourceField: "gender", TargetResource: ResourceTypePatient, TargetField: "gender"},
	}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 1 {
		t.Errorf("expected 1 unmapped, got %d", report.TotalCount)
	}
	if len(report.Fields) != 1 || report.Fields[0].SourceField != "unknown_field" {
		t.Errorf("unexpected unmapped fields: %v", report.Fields)
	}
}

func TestClassifyUnmapped_AllMapped(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "gender", Type: "code", Description: "Gender code"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
		{SourceField: "gender", TargetResource: ResourceTypePatient, TargetField: "gender"},
	}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 0 {
		t.Errorf("expected 0 unmapped, got %d", report.TotalCount)
	}
	if report.Summary != "All fields were successfully mapped. No unmapped fields." {
		t.Errorf("unexpected summary: %s", report.Summary)
	}
}

func TestClassifyUnmapped_EmptyFields(t *testing.T) {
	fields := []parser.Field{}
	mappings := []FieldMapping{}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 0 {
		t.Errorf("expected 0 unmapped for empty input, got %d", report.TotalCount)
	}
}

func TestClassifyUnmapped_ExplicitIgnore(t *testing.T) {
	fields := []parser.Field{
		{Name: "_internal_field", Type: "string", Description: "Internal use only"},
		{Name: "ignore_reason", Type: "string", Description: "To be deprecated"},
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 2 {
		t.Errorf("expected 2 unmapped, got %d", report.TotalCount)
	}

	ignored := GetUnmappedByReason(report, UnmappedReasonExplicitIgnore)
	if len(ignored) != 2 {
		t.Errorf("expected 2 explicitly ignored, got %d", len(ignored))
	}
}

func TestClassifyUnmapped_RequiresHuman(t *testing.T) {
	fields := []parser.Field{
		{Name: "diagnosis", Type: "string", Description: "Diagnosis: 待定 needs review"},
		{Name: "plan", Type: "string", Description: "Plan: 需人工 check required"},
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 2 {
		t.Errorf("expected 2 unmapped, got %d", report.TotalCount)
	}

	human := GetUnmappedByReason(report, UnmappedReasonRequiresHuman)
	if len(human) != 2 {
		t.Errorf("expected 2 requiring human, got %d", len(human))
	}
}

func TestClassifyUnmapped_TypeMismatch(t *testing.T) {
	fields := []parser.Field{
		{Name: "complex_type", Type: "unknown_type_xyz", Description: "A complex field"},
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)

	// unknown type -> TYPE_MISMATCH (or UNKNOWN_FIELD depending on classification logic)
	if report.TotalCount != 1 {
		t.Errorf("expected 1 unmapped, got %d", report.TotalCount)
	}
}

func TestClassifyUnmapped_MultipleReasons(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "_internal", Type: "string", Description: "Internal"},
		{Name: "diagnosis", Type: "string", Description: "Diagnosis: 待审核 needs review"},
		{Name: "unknown_custom", Type: "string", Description: "Custom unknown field"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)

	if report.TotalCount != 3 {
		t.Errorf("expected 3 unmapped, got %d", report.TotalCount)
	}

	ignored := GetUnmappedByReason(report, UnmappedReasonExplicitIgnore)
	if len(ignored) != 1 {
		t.Errorf("expected 1 explicitly ignored, got %d", len(ignored))
	}

	human := GetUnmappedByReason(report, UnmappedReasonRequiresHuman)
	if len(human) != 1 {
		t.Errorf("expected 1 requiring human, got %d", len(human))
	}

	unknown := GetUnmappedByReason(report, UnmappedReasonUnknownField)
	if len(unknown) != 1 {
		t.Errorf("expected 1 unknown field, got %d", len(unknown))
	}
}

func TestGenerateUnmappedSummary(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "unknown_field", Type: "string", Description: "Unknown"},
		{Name: "_ignore_this", Type: "string", Description: "Deprecated"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)
	summary := GenerateUnmappedSummary(report)

	if summary == "" {
		t.Errorf("summary should not be empty")
	}
	if !strings.Contains(summary, "Unmapped Fields Report") {
		t.Errorf("summary should contain header, got: %s", summary)
	}
	if !strings.Contains(summary, "unknown_field") {
		t.Errorf("summary should list unknown_field, got: %s", summary)
	}
}

func TestExportUnmappedReportJSON(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
		{Name: "unknown_field", Type: "string", Description: "Unknown"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)
	data, err := ExportUnmappedReportJSON(report)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Errorf("invalid JSON: %v", err)
	}

	if parsed["total_count"] == nil || int(parsed["total_count"].(float64)) != 1 {
		t.Errorf("expected total_count 1, got %v", parsed["total_count"])
	}

	if parsed["by_reason"] == nil {
		t.Errorf("by_reason should not be nil")
	}
}

func TestGetUnmappedByReason_Empty(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient identifier"},
	}
	mappings := []FieldMapping{
		{SourceField: "patient_id", TargetResource: ResourceTypePatient, TargetField: "identifier"},
	}

	report := ClassifyUnmapped(fields, mappings)
	result := GetUnmappedByReason(report, UnmappedReasonUnknownField)

	if len(result) != 0 {
		t.Errorf("expected 0 unknown fields, got %d", len(result))
	}
}

