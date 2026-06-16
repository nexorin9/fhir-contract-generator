package mapper

import (
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestMapToCodeableConcept(t *testing.T) {
	tests := []struct {
		name    string
		field   parser.Field
		wantErr bool
	}{
		{
			name: "normal code field",
			field: parser.Field{
				Name:        "lab_code",
				Type:        "string",
				Description: "Laboratory test code in LOINC system",
			},
			wantErr: false,
		},
		{
			name: "empty field name",
			field: parser.Field{
				Name: "",
			},
			wantErr: true,
		},
		{
			name: "status field maps correctly",
			field: parser.Field{
				Name:        "observation_status",
				Type:        "code",
				Description: "Status of the observation",
			},
			wantErr: false,
		},
		{
			name: "gender field",
			field: parser.Field{
				Name:        "patient_gender",
				Type:        "code",
				Description: "Patient gender code",
			},
			wantErr: false,
		},
		{
			name: "category field",
			field: parser.Field{
				Name:        "result_category",
				Type:        "string",
				Description: "Category of lab result",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MapToCodeableConcept(tt.field)
			if (err != nil) != tt.wantErr {
				t.Errorf("MapToCodeableConcept() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.SourceField != tt.field.Name {
					t.Errorf("SourceField = %v, want %v", result.SourceField, tt.field.Name)
				}
				if result.Confidence < ConfidenceLow {
					t.Errorf("Confidence should be at least LOW, got %v", result.Confidence)
				}
			}
		})
	}
}

func TestMapToCoding(t *testing.T) {
	tests := []struct {
		name    string
		field   parser.Field
		wantErr bool
	}{
		{
			name: "LOINC code field",
			field: parser.Field{
				Name:        "loinc_code",
				Type:        "string",
				Description: "LOINC code for lab test",
			},
			wantErr: false,
		},
		{
			name: "empty field name",
			field: parser.Field{
				Name: "",
			},
			wantErr: true,
		},
		{
			name: "SNOMED field",
			field: parser.Field{
				Name:        "snomed_code",
				Type:        "string",
				Description: "SNOMED-CT diagnosis code",
			},
			wantErr: false,
		},
		{
			name: "ICD field",
			field: parser.Field{
				Name:        "icd10_code",
				Type:        "string",
				Description: "ICD-10 diagnosis code",
			},
			wantErr: false,
		},
		{
			name: "status code field",
			field: parser.Field{
				Name:        "status",
				Type:        "code",
				Description: "Observation status",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MapToCoding(tt.field)
			if (err != nil) != tt.wantErr {
				t.Errorf("MapToCoding() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.SourceField != tt.field.Name {
					t.Errorf("SourceField = %v, want %v", result.SourceField, tt.field.Name)
				}
				if result.Code == "" {
					t.Errorf("Code should not be empty")
				}
				if result.System == "" {
					t.Errorf("System should not be empty")
				}
			}
		})
	}
}

func TestMapToQuantity(t *testing.T) {
	tests := []struct {
		name    string
		field   parser.Field
		wantErr bool
	}{
		{
			name: "glucose value with unit",
			field: parser.Field{
				Name:        "glucose_value",
				Type:        "number",
				Description: "Blood glucose concentration",
			},
			wantErr: false,
		},
		{
			name: "empty field name",
			field: parser.Field{
				Name: "",
			},
			wantErr: true,
		},
		{
			name: "weight field",
			field: parser.Field{
				Name:        "patient_weight",
				Type:        "number",
				Description: "Patient weight in kg",
			},
			wantErr: false,
		},
		{
			name: "concentration field",
			field: parser.Field{
				Name:        "hemoglobin_concentration",
				Type:        "number",
				Description: "Hemoglobin concentration g/dL",
			},
			wantErr: false,
		},
		{
			name: "rate field",
			field: parser.Field{
				Name:        "infusion_rate",
				Type:        "number",
				Description: "Infusion rate mL/h",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := MapToQuantity(tt.field)
			if (err != nil) != tt.wantErr {
				t.Errorf("MapToQuantity() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if result.SourceField != tt.field.Name {
					t.Errorf("SourceField = %v, want %v", result.SourceField, tt.field.Name)
				}
				if result.Value == "" {
					t.Errorf("Value should not be empty")
				}
				if result.System != "http://unitsofmeasure.org" {
					t.Errorf("System = %v, want http://unitsofmeasure.org", result.System)
				}
			}
		})
	}
}

func TestDiscoverCodeSystem(t *testing.T) {
	tests := []struct {
		name       string
		fieldName  string
		fieldValue string
		fieldType  string
		want       string
	}{
		{
			name:       "LOINC keyword",
			fieldName:  "loinc_test_code",
			fieldValue: "",
			fieldType:  "string",
			want:       "http://loinc.org",
		},
		{
			name:       "SNOMED keyword",
			fieldName:  "snomed_diagnosis",
			fieldValue: "",
			fieldType:  "string",
			want:       "http://snomed.info/sct",
		},
		{
			name:       "ICD10 keyword",
			fieldName:  "icd10_code",
			fieldValue: "",
			fieldType:  "string",
			want:       "http://hl7.org/fhir/sid/icd-10",
		},
		{
			name:       "status code type",
			fieldName:  "status",
			fieldValue: "",
			fieldType:  "code",
			want:       "http://terminology.hl7.org/CodeSystem/v3-ObservationStatus",
		},
		{
			name:       "interpretation field",
			fieldName:  "interpretation",
			fieldValue: "",
			fieldType:  "string",
			want:       "http://terminology.hl7.org/CodeSystem/v3-ObservationInterpretation",
		},
		{
			name:       "default local",
			fieldName:  "some_random_field",
			fieldValue: "",
			fieldType:  "string",
			want:       "http://example.org/fhir/codesystems/local",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := discoverCodeSystem(tt.fieldName, tt.fieldValue, tt.fieldType)
			if got != tt.want {
				t.Errorf("discoverCodeSystem() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestResolveCodeSystemShort(t *testing.T) {
	tests := []struct {
		name string
		uri  string
		want string
	}{
		{"LOINC", "http://loinc.org", "LOINC"},
		{"SNOMED", "http://snomed.info/sct", "SNOMED-CT"},
		{"local", "http://example.org/fhir/codesystems/local", "LOCAL"},
		{"unknown extracts last segment", "http://some-unknown.org", "SOME-UNKNOWN.ORG"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resolveCodeSystemShort(tt.uri)
			if got != tt.want {
				t.Errorf("resolveCodeSystemShort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsCodeableConceptType(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		fieldType string
		want      bool
	}{
		{"code type", "test_code", "code", true},
		{"status field", "observation_status", "string", true},
		{"gender field", "patient_gender", "code", true},
		{"string type defaults true", "patient_name", "string", true},
		{"string type defaults true", "test_value", "string", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isCodeableConceptType(tt.fieldName, tt.fieldType)
			if got != tt.want {
				t.Errorf("isCodeableConceptType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsQuantityType(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		fieldType string
		want      bool
	}{
		{"value field", "glucose_value", "number", true},
		{"quantity field", "concentration", "decimal", true},
		{"code type", "test_code", "code", false},
		{"regular string", "patient_name", "string", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isQuantityType(tt.fieldName, tt.fieldType)
			if got != tt.want {
				t.Errorf("isQuantityType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExtractUnit(t *testing.T) {
	tests := []struct {
		name        string
		fieldName   string
		description string
		want        string
	}{
		{"mg/dl unit", "glucose_value", "Blood glucose mg/dl", "mg/dl"},
		{"mmol/l unit", "sodium_level", "Sodium level mmol/L", "mmol/l"},
		{"no unit", "random_field", "Some description", "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractUnit(tt.fieldName, tt.description)
			if got != tt.want {
				t.Errorf("extractUnit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetAllCodeSystems(t *testing.T) {
	systems := GetAllCodeSystems()
	if len(systems) == 0 {
		t.Errorf("GetAllCodeSystems() returned empty map")
	}
	if _, ok := systems["loinc"]; !ok {
		t.Errorf("GetAllCodeSystems() missing loinc")
	}
	if _, ok := systems["snomed"]; !ok {
		t.Errorf("GetAllCodeSystems() missing snomed")
	}
}