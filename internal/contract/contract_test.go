package contract

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

func TestGenerateMarkdown(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "patient_name", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.name", Confidence: mapper.ConfidenceHigh, ValidationRule: "required"},
		{SourceField: "observation_code", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.code", Confidence: mapper.ConfidenceMedium, ValidationRule: "loinc"},
		{SourceField: "lab_value", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.value", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
	}

	result, err := GenerateMarkdown(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty markdown")
	}
	if !strings.Contains(result, "FHIR R4 接口契约文档") {
		t.Fatal("expected title in markdown")
	}
	if !strings.Contains(result, "patient_name") {
		t.Fatal("expected source field in markdown")
	}
	if !strings.Contains(result, "Patient") {
		t.Fatal("expected resource type in markdown")
	}
	if !strings.Contains(result, "高") && !strings.Contains(result, "中") {
		t.Fatal("expected confidence labels in markdown")
	}
}

func TestGenerateMarkdown_EmptyMappings(t *testing.T) {
	_, err := GenerateMarkdown([]mapper.FieldMapping{})
	if err == nil {
		t.Fatal("expected error for empty mappings")
	}
	if !strings.Contains(err.Error(), "no mappings") {
		t.Fatalf("expected 'no mappings' error, got: %v", err)
	}
}

func TestGenerateJSONSchema(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "patient_id", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.id", Confidence: mapper.ConfidenceHigh, ValidationRule: "UUID"},
		{SourceField: "obs_status", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.status", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
	}

	result, err := GenerateJSONSchema(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty JSON schema")
	}

	var schema map[string]interface{}
	if err := json.Unmarshal([]byte(result), &schema); err != nil {
		t.Fatalf("expected valid JSON, got parse error: %v", err)
	}
	if schema["title"] != "FHIR R4 Contract Schema" {
		t.Fatal("expected correct title in schema")
	}
	if schema["$schema"] != "http://json-schema.org/draft-07/schema#" {
		t.Fatal("expected correct schema URI")
	}
	props, ok := schema["properties"].(map[string]interface{})
	if !ok {
		t.Fatal("expected properties in schema")
	}
	if len(props) != 2 {
		t.Fatalf("expected 2 properties, got %d", len(props))
	}
}

func TestGenerateJSONSchema_EmptyMappings(t *testing.T) {
	_, err := GenerateJSONSchema([]mapper.FieldMapping{})
	if err == nil {
		t.Fatal("expected error for empty mappings")
	}
}

func TestGenerateHTMLReport(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "specimen_type", TargetResource: mapper.ResourceTypeSpecimen, TargetField: "Specimen.type", Confidence: mapper.ConfidenceHigh, ValidationRule: "SNOMED"},
		{SourceField: "practitioner_name", TargetResource: mapper.ResourceTypePractitioner, TargetField: "Practitioner.name", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
	}

	result, err := GenerateHTMLReport(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result == "" {
		t.Fatal("expected non-empty HTML")
	}
	if !strings.Contains(result, "<!DOCTYPE html>") {
		t.Fatal("expected DOCTYPE in HTML")
	}
	if !strings.Contains(result, "FHIR R4 接口契约文档") {
		t.Fatal("expected title in HTML")
	}
	if !strings.Contains(result, "specimen_type") {
		t.Fatal("expected source field in HTML")
	}
	if !strings.Contains(result, "badge") {
		t.Fatal("expected confidence badge in HTML")
	}
}

func TestGenerateHTMLReport_EmptyMappings(t *testing.T) {
	_, err := GenerateHTMLReport([]mapper.FieldMapping{})
	if err == nil {
		t.Fatal("expected error for empty mappings")
	}
}

func TestGenerateMarkdown_MultipleResourceTypes(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "p1", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.name", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "o1", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.code", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
		{SourceField: "d1", TargetResource: mapper.ResourceTypeDiagnosticReport, TargetField: "DiagnosticReport.status", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "s1", TargetResource: mapper.ResourceTypeSpecimen, TargetField: "Specimen.type", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
	}

	result, err := GenerateMarkdown(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(result, "### Patient") {
		t.Fatal("expected Patient section in markdown")
	}
	if !strings.Contains(result, "### Observation") {
		t.Fatal("expected Observation section in markdown")
	}
	if !strings.Contains(result, "### DiagnosticReport") {
		t.Fatal("expected DiagnosticReport section in markdown")
	}
	if !strings.Contains(result, "### Specimen") {
		t.Fatal("expected Specimen section in markdown")
	}
}

func TestGenerateJSONSchema_AllConfidenceLevels(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "f1", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.name", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "f2", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.status", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
		{SourceField: "f3", TargetResource: mapper.ResourceTypeSpecimen, TargetField: "Specimen.type", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
		{SourceField: "f4", TargetResource: mapper.ResourceTypeDevice, TargetField: "Device.name", Confidence: mapper.ConfidenceNone, ValidationRule: ""},
	}

	result, err := GenerateJSONSchema(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	var schema map[string]interface{}
	if err := json.Unmarshal([]byte(result), &schema); err != nil {
		t.Fatalf("expected valid JSON: %v", err)
	}
	resources, ok := schema["x-fhir-resources"].(map[string]interface{})
	if !ok {
		t.Fatal("expected x-fhir-resources in schema")
	}
	if len(resources) != 4 {
		t.Fatalf("expected 4 resource types, got %d", len(resources))
	}
}

func TestGenerateMarkdown_SpecialCharacters(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "field|with|pipes", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.name", Confidence: mapper.ConfidenceHigh, ValidationRule: "required|non-empty"},
	}

	result, err := GenerateMarkdown(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if strings.Contains(result, "field|with|pipes") {
		t.Fatal("pipes should be escaped in markdown table")
	}
	if !strings.Contains(result, "field\\|with\\|pipes") {
		t.Fatal("pipes should be escaped with backslash")
	}
}

func TestSummaryStats(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "f1", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.name", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "f2", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.code", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
		{SourceField: "f3", TargetResource: mapper.ResourceTypeSpecimen, TargetField: "Specimen.type", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
		{SourceField: "f4", TargetResource: mapper.ResourceTypeDevice, TargetField: "Device.name", Confidence: mapper.ConfidenceNone, ValidationRule: ""},
	}

	result, err := GenerateMarkdown(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(result, "高置信度: 1") {
		t.Fatalf("expected high confidence count 1, got: %s", result)
	}
	if !strings.Contains(result, "中置信度: 1") {
		t.Fatalf("expected medium confidence count 1, got: %s", result)
	}
	if !strings.Contains(result, "低置信度: 1") {
		t.Fatalf("expected low confidence count 1, got: %s", result)
	}
	if !strings.Contains(result, "无置信度: 1") {
		t.Fatalf("expected no confidence count 1, got: %s", result)
	}
}

func TestGenerateHTMLReport_PrintReady(t *testing.T) {
	mappings := []mapper.FieldMapping{
		{SourceField: "test_field", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.value", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
	}

	result, err := GenerateHTMLReport(mappings)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(result, "@media print") {
		t.Fatal("expected print CSS media query for print-ready HTML")
	}
	if !strings.Contains(result, "page-break") {
		t.Fatal("expected page break support for long documents")
	}
}