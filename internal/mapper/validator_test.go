package mapper

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestValidateResource_ValidPatient(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Patient",
		"id": "example-001",
		"name": [{"family": "张三"}]
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Valid {
		t.Errorf("expected valid result, got errors: %v", result.Errors)
	}
}

func TestValidateResource_MissingResourceType(t *testing.T) {
	resource := []byte(`{"id": "example-001"}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for missing resourceType")
	}
	if len(result.Errors) == 0 {
		t.Error("expected at least one error")
	}
}

func TestValidateResource_IllegalCharacters(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Patient",
		"id": "example-001",
		"name": [{"family": "test<script>"}]
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for illegal characters in name")
	}
}

func TestValidateResource_InvalidJSON(t *testing.T) {
	resource := []byte(`{invalid json}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for invalid JSON")
	}
}

func TestValidateResource_ObservationMissingRequired(t *testing.T) {
	// Observation requires id, status, code
	resource := []byte(`{
		"resourceType": "Observation",
		"id": "obs-001"
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for missing required fields")
	}
}

func TestValidateResource_ValidObservation(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Observation",
		"id": "obs-001",
		"status": "final",
		"code": {
			"coding": [{
				"system": "http://loinc.org",
				"code": "12345-7",
				"display": "Test Observation"
			}]
		}
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Valid {
		t.Errorf("expected valid result, got errors: %v", result.Errors)
	}
}

func TestValidateResource_UnrecognizedResourceType(t *testing.T) {
	resource := []byte(`{
		"resourceType": "UnknownResource",
		"id": "example-001"
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be valid but with warning about unrecognized type
	if len(result.Warnings) == 0 {
		t.Error("expected warning for unrecognized resource type")
	}
}

func TestValidateResource_CodingArray(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Observation",
		"id": "obs-002",
		"status": "final",
		"code": {
			"coding": [
				{"system": "http://loinc.org", "code": "12345-7", "display": "Test"},
				{"system": "http://snomed.info/sct", "code": "123456", "display": "Test SNOMED"}
			]
		}
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Valid {
		t.Errorf("expected valid result, got errors: %v", result.Errors)
	}
}

func TestValidateMappings_EmptyList(t *testing.T) {
	var mappings []FieldMapping
	result, err := ValidateMappings(mappings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Warnings) == 0 {
		t.Error("expected warning for empty mappings list")
	}
}

func TestValidateMappings_ValidMappings(t *testing.T) {
	mappings := []FieldMapping{
		{
			SourceField:    "patient_id",
			TargetResource: ResourceTypePatient,
			TargetField:    "id",
			Confidence:     ConfidenceHigh,
		},
		{
			SourceField:    "name",
			TargetResource: ResourceTypePatient,
			TargetField:    "name",
			Confidence:     ConfidenceMedium,
		},
	}
	result, err := ValidateMappings(mappings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Valid {
		t.Errorf("expected valid result, got errors: %v", result.Errors)
	}
}

func TestValidateMappings_MissingRequiredFields(t *testing.T) {
	// Only mapping name, missing id which is required for Patient
	mappings := []FieldMapping{
		{
			SourceField:    "name",
			TargetResource: ResourceTypePatient,
			TargetField:    "name",
			Confidence:     ConfidenceMedium,
		},
	}
	result, err := ValidateMappings(mappings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should be valid but with a warning about missing required field
	if len(result.Warnings) == 0 {
		t.Error("expected warning about missing required 'id' field")
	}
}

func TestValidateMappings_EmptySourceField(t *testing.T) {
	mappings := []FieldMapping{
		{
			SourceField:    "",
			TargetResource: ResourceTypePatient,
			TargetField:    "id",
			Confidence:     ConfidenceHigh,
		},
	}
	result, err := ValidateMappings(mappings)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for empty SourceField")
	}
}

func TestGetValidationErrors(t *testing.T) {
	result := ValidationResult{
		Valid: false,
		Errors: []ValidationError{
			{Field: "resourceType", Message: "required field is missing"},
			{Field: "code", Message: "code is required"},
		},
	}
	errors := GetValidationErrors(result)
	if len(errors) != 2 {
		t.Errorf("expected 2 errors, got %d", len(errors))
	}
	if !strings.Contains(errors[0], "resourceType") {
		t.Error("expected error to contain field name")
	}
}

func TestGetValidationWarnings(t *testing.T) {
	result := ValidationResult{
		Valid: true,
		Warnings: []ValidationWarning{
			{Field: "code.system", Message: "system field is recommended"},
		},
	}
	warnings := GetValidationWarnings(result)
	if len(warnings) != 1 {
		t.Errorf("expected 1 warning, got %d", len(warnings))
	}
}

func TestValidateResource_NestedStructure(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Observation",
		"id": "obs-003",
		"status": "final",
		"code": {
			"coding": [{
				"system": "http://loinc.org",
				"code": "12345-7"
			}]
		},
		"valueString": "normal",
		"component": [
			{
				"code": {"coding": [{"code": "abc"}]},
				"valueString": "100"
			}
		]
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Valid {
		t.Errorf("expected valid result for nested structure, got errors: %v", result.Errors)
	}
}

func TestFieldExists(t *testing.T) {
	doc := map[string]interface{}{
		"resourceType": "Patient",
		"name": []interface{}{
			map[string]interface{}{
				"family": "张三",
			},
		},
	}

	if !fieldExists(doc, "resourceType") {
		t.Error("expected resourceType to exist")
	}
	if !fieldExists(doc, "name") {
		t.Error("expected name to exist")
	}
	if fieldExists(doc, "id") {
		t.Error("expected id to not exist")
	}
}

func TestValidateResource_EmptyCodeInCoding(t *testing.T) {
	resource := []byte(`{
		"resourceType": "Observation",
		"id": "obs-empty-code",
		"status": "final",
		"code": {
			"coding": [{"code": ""}]
		}
	}`)
	result, err := ValidateResource(resource)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for empty code in coding")
	}
}

func TestValidateResource_DeepNesting(t *testing.T) {
	doc := map[string]interface{}{}
	current := doc
	for i := 0; i < 20; i++ {
		current["level"+string(rune('0'+i%10))] = map[string]interface{}{}
		current = current["level"+string(rune('0'+i%10))].(map[string]interface{})
	}
	current["value"] = "deep value <script>"
	raw, _ := json.Marshal(doc)

	result, err := ValidateResource(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Valid {
		t.Error("expected invalid result for illegal chars at depth")
	}
}