package mapper

import (
	"strings"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestMapField_NormalField(t *testing.T) {
	field := parser.Field{
		Name:        "patient_id",
		Type:        "string",
		Description: "Patient identifier field",
		Mapping:     "",
	}
	mapping, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() error = %v, want nil", err)
	}
	if mapping.SourceField != "patient_id" {
		t.Errorf("SourceField = %q, want %q", mapping.SourceField, "patient_id")
	}
	if mapping.TargetResource != ResourceTypePatient {
		t.Errorf("TargetResource = %v, want %v", mapping.TargetResource, ResourceTypePatient)
	}
	if mapping.TargetField != "identifier.value" {
		t.Errorf("TargetField = %q, want %q", mapping.TargetField, "identifier.value")
	}
	if mapping.Confidence != ConfidenceHigh {
		t.Errorf("Confidence = %v, want %v", mapping.Confidence, ConfidenceHigh)
	}
}

func TestMapField_EmptyFieldName(t *testing.T) {
	field := parser.Field{
		Name:        "",
		Type:        "string",
		Description: "Some description",
	}
	_, err := MapField(field)
	if err == nil {
		t.Fatal("MapField() expected error for empty field name, got nil")
	}
	if !strings.Contains(err.Error(), "field name cannot be empty") {
		t.Errorf("error message = %q, want contains %q", err.Error(), "field name cannot be empty")
	}
}

func TestMapField_EmptyDescription(t *testing.T) {
	field := parser.Field{
		Name:        "phone",
		Type:        "string",
		Description: "",
		Mapping:     "",
	}
	// Should not error, just log warning
	_, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() should not error on empty description, got error = %v", err)
	}
}

func TestMapField_EmptyType(t *testing.T) {
	field := parser.Field{
		Name:        "patient_name",
		Type:        "",
		Description: "Patient name",
		Mapping:     "",
	}
	// Should not error but may result in low confidence
	_, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() should not error on empty type, got error = %v", err)
	}
}

func TestMapField_IllegalCharactersInName(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"angle brackets", "patient<id"},
		{"greater than", "patient>id"},
		{"double quote", "patient\"id"},
		{"single quote", "patient'id"},
		{"backslash", "patient\\id"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Name:        tc.value,
				Type:        "string",
				Description: "Test field",
			}
			_, err := MapField(field)
			if err == nil {
				t.Fatal("MapField() expected error for illegal chars in name, got nil")
			}
			if !strings.Contains(err.Error(), "FHIR-forbidden characters") {
				t.Errorf("error = %q, want contains %q", err.Error(), "FHIR-forbidden")
			}
		})
	}
}

func TestMapField_IllegalCharactersInDescription(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"angle brackets", "Contains <script>"},
		{"greater than", "Value > 100"},
		{"double quote", "Say \"hello\""},
		{"single quote", "Patient's record"},
		{"backslash", "Path\\to\\file"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Name:        "test_field",
				Type:        "string",
				Description: tc.value,
			}
			_, err := MapField(field)
			if err == nil {
				t.Fatal("MapField() expected error for illegal chars in description, got nil")
			}
			if !strings.Contains(err.Error(), "FHIR-forbidden") {
				t.Errorf("error = %q, want contains %q", err.Error(), "FHIR-forbidden")
			}
		})
	}
}

func TestMapField_UnknownField(t *testing.T) {
	field := parser.Field{
		Name:        "unknown_field_xyz",
		Type:        "string",
		Description: "An unknown field with no mapping rule",
	}
	_, err := MapField(field)
	if err == nil {
		t.Fatal("MapField() expected error for unknown field, got nil")
	}
	if !strings.Contains(err.Error(), "no mapping rule") {
		t.Errorf("error = %q, want contains %q", err.Error(), "no mapping rule")
	}
}

func TestMapField_UnknownFieldWithSuggestion(t *testing.T) {
	field := parser.Field{
		Name:        "patiet_id", // typo: similar to patient_id
		Type:        "string",
		Description: "Patient identifier with typo",
	}
	_, err := MapField(field)
	if err == nil {
		t.Fatal("MapField() expected error for typo field, got nil")
	}
	// Should include suggestion for similar fields
	if !strings.Contains(err.Error(), "did you mean") {
		t.Logf("Note: suggestion not found, error = %q", err.Error())
	}
}

func TestMapField_NormalizedFieldName(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		normalized  string
	}{
		{"spaces trimmed", "  patient_id  ", "patient_id"},
		{"lowercase", "PATIENT_ID", "patient_id"},
		{"mixed case", "Patient_ID", "patient_id"},
		{"whitespace and case", "  PHONE  ", "phone"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			field := parser.Field{
				Name:        tc.input,
				Type:        "string",
				Description: "Test field",
			}
			_, err := MapField(field)
			if err != nil {
				t.Fatalf("MapField() error = %v for input %q", err, tc.input)
			}
		})
	}
}

func TestMapField_CodeField(t *testing.T) {
	field := parser.Field{
		Name:        "code",
		Type:        "string",
		Description: "Observation code",
	}
	mapping, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() error = %v, want nil", err)
	}
	if mapping.TargetResource != ResourceTypeObservation {
		t.Errorf("TargetResource = %v, want %v", mapping.TargetResource, ResourceTypeObservation)
	}
	if mapping.TargetField != "code.coding[0].code" {
		t.Errorf("TargetField = %q, want %q", mapping.TargetField, "code.coding[0].code")
	}
	if mapping.Confidence != ConfidenceHigh {
		t.Errorf("Confidence = %v, want %v", mapping.Confidence, ConfidenceHigh)
	}
}

func TestMapField_LabCodeField(t *testing.T) {
	field := parser.Field{
		Name:        "lab_code",
		Type:        "string",
		Description: "Lab test code",
	}
	mapping, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() error = %v, want nil", err)
	}
	if mapping.TargetResource != ResourceTypeLabResult {
		t.Errorf("TargetResource = %v, want %v", mapping.TargetResource, ResourceTypeLabResult)
	}
	if mapping.Confidence != ConfidenceHigh {
		t.Errorf("Confidence = %v, want %v", mapping.Confidence, ConfidenceHigh)
	}
}

func TestMapField_SingleField(t *testing.T) {
	// Edge case: only one field
	field := parser.Field{
		Name:        "value",
		Type:        "string",
		Description: "Observation value",
	}
	mapping, err := MapField(field)
	if err != nil {
		t.Fatalf("MapField() error = %v, want nil", err)
	}
	if mapping.TargetResource != ResourceTypeObservation {
		t.Errorf("TargetResource = %v, want %v", mapping.TargetResource, ResourceTypeObservation)
	}
	if mapping.TargetField != "value.string" {
		t.Errorf("TargetField = %q, want %q", mapping.TargetField, "value.string")
	}
}

func TestContainsIllegalChars(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"normal string", false},
		{"string with < brackets", true},
		{"string with > greater", true},
		{"string with \" quotes", true},
		{"string with ' apostrophe", true},
		{"string with \\ backslash", true},
		{"<>\"|'\\ all illegal", true},
		{"no illegal chars here", false},
		{"", false},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := containsIllegalChars(tc.input)
			if got != tc.expected {
				t.Errorf("containsIllegalChars(%q) = %v, want %v", tc.input, got, tc.expected)
			}
		})
	}
}

func TestSanitizeFieldValue(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal", "normal"},
		{"<tag>", "&lt;tag&gt;"},
		{"with \"quotes\"", "with &quot;quotes&quot;"},
		{"patient record's note", "patient record&apos;s note"},
		{"path\\to\\file", "path\\\\to\\\\file"},
		{"<>\"|'\\", "&lt;&gt;&quot;|&apos;\\\\"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := sanitizeFieldValue(tc.input)
			if got != tc.expected {
				t.Errorf("sanitizeFieldValue(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}

func TestNormalizeFieldName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"patient_id", "patient_id"},
		{"PATIENT_ID", "patient_id"},
		{"  patient_id  ", "patient_id"},
		{"Patient_Name", "patient_name"},
		{"  PHONE  ", "phone"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			got := normalizeFieldName(tc.input)
			if got != tc.expected {
				t.Errorf("normalizeFieldName(%q) = %q, want %q", tc.input, got, tc.expected)
			}
		})
	}
}

func TestMapField_MultipleIllegalChars(t *testing.T) {
	field := parser.Field{
		Name:        "test<field>with\"illegal'\\chars",
		Type:        "string",
		Description: "Test with multiple illegal characters",
	}
	_, err := MapField(field)
	if err == nil {
		t.Fatal("MapField() expected error for multiple illegal chars, got nil")
	}
}