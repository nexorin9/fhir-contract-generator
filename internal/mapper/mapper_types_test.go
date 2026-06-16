package mapper

import (
	"testing"
)

func TestAllResourceTypes(t *testing.T) {
	types := AllResourceTypes()
	if len(types) != 8 {
		t.Errorf("expected 8 resource types, got %d", len(types))
	}
}

func TestResourceTypeIsValid(t *testing.T) {
	tests := []struct {
		rt    ResourceType
		valid bool
	}{
		{ResourceTypePatient, true},
		{ResourceTypeObservation, true},
		{ResourceTypeLabResult, true},
		{ResourceTypeDiagnosticReport, true},
		{ResourceTypeSpecimen, true},
		{ResourceTypeOrganization, true},
		{ResourceTypePractitioner, true},
		{ResourceTypeDevice, true},
		{ResourceType("Invalid"), false},
		{ResourceType(""), false},
	}

	for _, tc := range tests {
		if got := tc.rt.IsValid(); got != tc.valid {
			t.Errorf("ResourceType(%q).IsValid() = %v, want %v", tc.rt, got, tc.valid)
		}
	}
}

func TestResourceTypeString(t *testing.T) {
	if got := ResourceTypePatient.String(); got != "Patient" {
		t.Errorf("ResourceTypePatient.String() = %q, want %q", got, "Patient")
	}
}

func TestNewFieldMapping(t *testing.T) {
	tests := []struct {
		name          string
		sourceField   string
		targetRes    ResourceType
		targetField  string
		confidence   ConfidenceScore
		validation   string
		wantErr       bool
	}{
		{
			name:         "valid mapping",
			sourceField:  "patient_id",
			targetRes:    ResourceTypePatient,
			targetField:  "identifier",
			confidence:   ConfidenceHigh,
			validation:   "required",
			wantErr:      false,
		},
		{
			name:         "empty source field",
			sourceField:  "",
			targetRes:    ResourceTypePatient,
			targetField:  "identifier",
			confidence:   ConfidenceHigh,
			validation:   "required",
			wantErr:      true,
		},
		{
			name:         "invalid resource type",
			sourceField:  "patient_id",
			targetRes:    ResourceType("Invalid"),
			targetField:  "identifier",
			confidence:   ConfidenceHigh,
			validation:   "required",
			wantErr:      true,
		},
		{
			name:         "empty target field",
			sourceField:  "patient_id",
			targetRes:    ResourceTypePatient,
			targetField:  "",
			confidence:   ConfidenceHigh,
			validation:   "required",
			wantErr:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewFieldMapping(tc.sourceField, tc.targetRes, tc.targetField, tc.confidence, tc.validation)
			if (err != nil) != tc.wantErr {
				t.Errorf("NewFieldMapping() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestGetResourceTypes(t *testing.T) {
	types := GetResourceTypes()
	if len(types) != 8 {
		t.Errorf("GetResourceTypes() returned %d types, want 8", len(types))
	}
}

func TestMappingResultStructure(t *testing.T) {
	result := MappingResult{
		Mappings: []FieldMapping{},
		Unmapped: []FieldMapping{},
		Errors:   []MappingError{},
	}

	if result.Mappings == nil {
		t.Error("MappingResult.Mappings should not be nil")
	}
	if result.Unmapped == nil {
		t.Error("MappingResult.Unmapped should not be nil")
	}
	if result.Errors == nil {
		t.Error("MappingResult.Errors should not be nil")
	}
}

func TestUnmappedReasonConstants(t *testing.T) {
	reasons := []UnmappedReason{
		UnmappedReasonUnknownField,
		UnmappedReasonTypeMismatch,
		UnmappedReasonRequiresHuman,
		UnmappedReasonExplicitIgnore,
	}

	if len(reasons) != 4 {
		t.Errorf("expected 4 unmapped reason constants, got %d", len(reasons))
	}

	expected := map[UnmappedReason]string{
		UnmappedReasonUnknownField:   "UNKNOWN_FIELD",
		UnmappedReasonTypeMismatch:   "TYPE_MISMATCH",
		UnmappedReasonRequiresHuman:  "REQUIRES_HUMAN",
		UnmappedReasonExplicitIgnore: "EXPLICIT_IGNORE",
	}

	for _, r := range reasons {
		if string(r) != expected[r] {
			t.Errorf("UnmappedReason %v = %q, want %q", r, string(r), expected[r])
		}
	}
}