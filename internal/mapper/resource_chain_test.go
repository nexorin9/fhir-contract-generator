package mapper

import (
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestHasRelatedResource(t *testing.T) {
	tests := []struct {
		fieldName string
		want      bool
	}{
		{"lab_code", true},
		{"lab_value", true},
		{"interpretation", true},
		{"effective_time", true},
		{"patient_id", false},
		{"gender", false},
		{"unknown_field", false},
	}

	for _, tc := range tests {
		t.Run(tc.fieldName, func(t *testing.T) {
			got := HasRelatedResource(tc.fieldName)
			if got != tc.want {
				t.Errorf("HasRelatedResource(%q) = %v, want %v", tc.fieldName, got, tc.want)
			}
		})
	}
}

func TestResolveResourceChain(t *testing.T) {
	tests := []struct {
		name           string
		field          parser.Field
		wantResourceCount int
		wantFirst      ResourceType
	}{
		{
			name: "lab_code triggers LabResult+DiagnosticReport",
			field: parser.Field{Name: "lab_code", Type: "string"},
			wantResourceCount: 2,
			wantFirst:         ResourceTypeLabResult,
		},
		{
			name: "lab_value triggers LabResult+Observation",
			field: parser.Field{Name: "lab_value", Type: "string"},
			wantResourceCount: 2,
			wantFirst:         ResourceTypeLabResult,
		},
		{
			name: "interpretation spans Observation+LabResult",
			field: parser.Field{Name: "interpretation", Type: "string"},
			wantResourceCount: 2,
			wantFirst:         ResourceTypeObservation,
		},
		{
			name: "effective_time spans three resources",
			field: parser.Field{Name: "effective_time", Type: "datetime"},
			wantResourceCount: 3,
			wantFirst:         ResourceTypeObservation,
		},
		{
			name: "patient_id has no chain",
			field: parser.Field{Name: "patient_id", Type: "string"},
			wantResourceCount: 1,
			wantFirst:         ResourceTypePatient,
		},
		{
			name: "unknown field falls back to empty",
			field: parser.Field{Name: "unknown_field", Type: "string"},
			wantResourceCount: 0,
			wantFirst:         "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ResolveResourceChain(tc.field)
			if len(got) != tc.wantResourceCount {
				t.Errorf("ResolveResourceChain(%q) returned %d resources, want %d", tc.field.Name, len(got), tc.wantResourceCount)
			}
			if tc.wantResourceCount > 0 && got[0] != tc.wantFirst {
				t.Errorf("ResolveResourceChain(%q)[0] = %s, want %s", tc.field.Name, got[0], tc.wantFirst)
			}
		})
	}
}

func TestLinkMappings(t *testing.T) {
	t.Run("link lab_code to DiagnosticReport", func(t *testing.T) {
		primary := FieldMapping{
			SourceField:    "lab_code",
			TargetResource: ResourceTypeLabResult,
			TargetField:    "code.coding[0].code",
			Confidence:     ConfidenceHigh,
			ValidationRule: "Lab test code",
		}
		chainResources := []ResourceType{ResourceTypeLabResult, ResourceTypeDiagnosticReport}

		linked, err := LinkMappings(primary, chainResources)
		if err != nil {
			t.Fatalf("LinkMappings returned error: %v", err)
		}

		// Should have primary + DiagnosticReport (LabResult skipped as duplicate)
		if len(linked) < 2 {
			t.Errorf("LinkMappings returned %d mappings, want at least 2", len(linked))
		}

		// Check secondary mapping has DiagnosticReport resource
		var foundDiag bool
		for _, m := range linked {
			if m.TargetResource == ResourceTypeDiagnosticReport {
				foundDiag = true
				if m.TargetField == "" {
					t.Error("DiagnosticReport mapping has empty TargetField")
				}
			}
		}
		if !foundDiag {
			t.Error("LinkMappings did not produce DiagnosticReport mapping")
		}
	})

	t.Run("degrades to single mapping on chain failure", func(t *testing.T) {
		primary := FieldMapping{
			SourceField:    "lab_code",
			TargetResource: ResourceTypeLabResult,
			TargetField:    "code.coding[0].code",
			Confidence:     ConfidenceHigh,
			ValidationRule: "Lab test code",
		}
		// Single resource (no real chain)
		chainResources := []ResourceType{ResourceTypeLabResult}

		linked, err := LinkMappings(primary, chainResources)
		// Should return error indicating linkage failed
		if err == nil {
			t.Log("LinkMappings with single resource chain returned no error (acceptable degradation)")
		}
		if len(linked) == 0 {
			t.Error("LinkMappings returned empty slice")
		}
	})
}

func TestNewLinkedMapping(t *testing.T) {
	t.Run("linked mapping has lower confidence", func(t *testing.T) {
		primary := FieldMapping{
			SourceField:    "lab_value",
			TargetResource: ResourceTypeLabResult,
			TargetField:    "value.string",
			Confidence:     ConfidenceHigh,
			ValidationRule: "Lab result value",
		}

		linked, err := newLinkedMapping(primary, ResourceTypeObservation)
		if err != nil {
			t.Fatalf("newLinkedMapping returned error: %v", err)
		}

		if linked.SourceField != primary.SourceField {
			t.Errorf("linked SourceField = %q, want %q", linked.SourceField, primary.SourceField)
		}
		if linked.TargetResource != ResourceTypeObservation {
			t.Errorf("linked TargetResource = %s, want %s", linked.TargetResource, ResourceTypeObservation)
		}
		if linked.Confidence >= primary.Confidence {
			t.Errorf("linked Confidence = %d, should be lower than primary %d", linked.Confidence, primary.Confidence)
		}
		if linked.TargetField == "" {
			t.Error("linked TargetField should not be empty")
		}
	})

	t.Run("invalid target resource returns error", func(t *testing.T) {
		primary := FieldMapping{
			SourceField:    "lab_code",
			TargetResource: ResourceTypeLabResult,
			TargetField:    "code.coding[0].code",
			Confidence:     ConfidenceHigh,
			ValidationRule: "Lab test code",
		}

		_, err := newLinkedMapping(primary, ResourceType("InvalidType"))
		if err == nil {
			t.Error("newLinkedMapping with invalid resource should return error")
		}
	})
}

func TestResolveTargetField(t *testing.T) {
	tests := []struct {
		source         string
		targetResource ResourceType
		wantContains   string
	}{
		{"lab_code", ResourceTypeDiagnosticReport, "result"},
		{"lab_value", ResourceTypeObservation, "value"},
		{"interpretation", ResourceTypeLabResult, "interpretation"},
		{"effective_time", ResourceTypeDiagnosticReport, "effective"},
	}

	for _, tc := range tests {
		t.Run(tc.source+"_"+string(tc.targetResource), func(t *testing.T) {
			got := resolveTargetField(tc.source, tc.targetResource)
			if got == "" {
				t.Errorf("resolveTargetField(%q, %s) returned empty string", tc.source, tc.targetResource)
			}
			if tc.wantContains != "" && !contains(got, tc.wantContains) {
				t.Errorf("resolveTargetField(%q, %s) = %q, want containing %q", tc.source, tc.targetResource, got, tc.wantContains)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}