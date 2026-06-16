package mapper

import (
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestGetConfidenceLabel(t *testing.T) {
	tests := []struct {
		score    ConfidenceScore
		expected string
	}{
		{ConfidenceHigh, "HIGH"},
		{ConfidenceMedium, "MEDIUM"},
		{ConfidenceLow, "LOW"},
		{ConfidenceNone, "NONE"},
		{ConfidenceScore(99), "UNKNOWN"},
	}

	for _, tc := range tests {
		result := GetConfidenceLabel(tc.score)
		if result != tc.expected {
			t.Errorf("GetConfidenceLabel(%v) = %q, want %q", tc.score, result, tc.expected)
		}
	}
}

func TestGetConfidenceReasons(t *testing.T) {
	tests := []struct {
		score         ConfidenceScore
		minLen        int
		firstExpected string
	}{
		{ConfidenceHigh, 3, "Exact field name match in rule library"},
		{ConfidenceMedium, 3, "Field name similar to known mapping pattern"},
		{ConfidenceLow, 4, "No direct rule match found"},
		{ConfidenceNone, 4, "No matching rule in library"},
	}

	for _, tc := range tests {
		reasons := GetConfidenceReasons(tc.score)
		if len(reasons) < tc.minLen {
			t.Errorf("GetConfidenceReasons(%v) returned %d reasons, want at least %d", tc.score, len(reasons), tc.minLen)
		}
		if reasons[0] != tc.firstExpected {
			t.Errorf("GetConfidenceReasons(%v)[0] = %q, want %q", tc.score, reasons[0], tc.firstExpected)
		}
	}
}

func TestCalcConfidenceFromRule(t *testing.T) {
	tests := []struct {
		name         string
		fieldName    string
		fieldType    string
		ruleName     string
		ruleType     string
		want         ConfidenceScore
	}{
		// Exact match -> HIGH
		{"exact match", "patient_id", "string", "patient_id", "string", ConfidenceHigh},
		{"exact match case insensitive", "PATIENT_ID", "string", "patient_id", "string", ConfidenceHigh},

		// Same name, compatible type -> HIGH
		{"same name compatible type", "patient_id", "string", "patient_id", "code", ConfidenceHigh},

		// Similar name, same type -> MEDIUM
		{"similar name same type", "patient_identifier", "string", "patient_id", "string", ConfidenceMedium},

		// Same name, different type -> MEDIUM
		{"same name different type", "patient_id", "string", "patient_id", "integer", ConfidenceMedium},

		// Similar name, different type -> LOW
		{"similar name different type", "patient_identifier", "string", "patient_id", "integer", ConfidenceLow},

		// No match -> NONE
		{"no match", "unknown_field", "string", "patient_id", "string", ConfidenceNone},

		// Type only match with different name -> LOW
		{"type match different name", "some_field", "string", "patient_id", "string", ConfidenceNone},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalcConfidenceFromRule(tc.fieldName, tc.fieldType, tc.ruleName, tc.ruleType)
			if got != tc.want {
				t.Errorf("CalcConfidenceFromRule(%q, %q, %q, %q) = %v, want %v",
					tc.fieldName, tc.fieldType, tc.ruleName, tc.ruleType, got, tc.want)
			}
		})
	}
}

func TestConfidenceScoreIsValid(t *testing.T) {
	validScores := []ConfidenceScore{ConfidenceNone, ConfidenceLow, ConfidenceMedium, ConfidenceHigh}
	invalidScores := []ConfidenceScore{ConfidenceScore(-1), ConfidenceScore(4), ConfidenceScore(99)}

	for _, cs := range validScores {
		if !cs.IsValid() {
			t.Errorf("ConfidenceScore(%d).IsValid() = false, want true", cs)
		}
	}

	for _, cs := range invalidScores {
		if cs.IsValid() {
			t.Errorf("ConfidenceScore(%d).IsValid() = true, want false", cs)
		}
	}
}

func TestIsNameSimilar(t *testing.T) {
	tests := []struct {
		name1   string
		name2   string
		isSim   bool
	}{
		{"patient_id", "patient_id", true},
		{"patient identifier", "patient_id", false},
		{"patient-id", "patient_id", false},
		{"foo", "bar", false},
		{"patient", "patient", true},
		{"observation_code", "code", true},
	}

	for _, tc := range tests {
		t.Run(tc.name1+"_"+tc.name2, func(t *testing.T) {
			got := isNameSimilar(tc.name1, tc.name2)
			if got != tc.isSim {
				t.Errorf("isNameSimilar(%q, %q) = %v, want %v", tc.name1, tc.name2, got, tc.isSim)
			}
		})
	}
}

func TestIsTypeCompatible(t *testing.T) {
	tests := []struct {
		source string
		target string
		compat bool
	}{
		{"string", "string", true},
		{"string", "code", true},
		{"string", "id", true},
		{"integer", "integer", true},
		{"integer", "positiveInt", true},
		{"number", "decimal", true},
		{"boolean", "boolean", true},
		{"datetime", "dateTime", true},
		{"string", "integer", false},
		{"integer", "string", false},
		{"string", "boolean", false},
	}

	for _, tc := range tests {
		t.Run(tc.source+"_"+tc.target, func(t *testing.T) {
			got := isTypeCompatible(tc.source, tc.target)
			if got != tc.compat {
				t.Errorf("isTypeCompatible(%q, %q) = %v, want %v", tc.source, tc.target, got, tc.compat)
			}
		})
	}
}

func TestCalcConfidence(t *testing.T) {
	// Test that CalcConfidence returns the confidence from the mapping
	tests := []struct {
		name     string
		conf     ConfidenceScore
		expected ConfidenceScore
	}{
		{"high confidence", ConfidenceHigh, ConfidenceHigh},
		{"medium confidence", ConfidenceMedium, ConfidenceMedium},
		{"low confidence", ConfidenceLow, ConfidenceLow},
		{"no confidence", ConfidenceNone, ConfidenceNone},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mapping := FieldMapping{Confidence: tc.conf}
			got := CalcConfidence(parser.Field{}, mapping)
			if got != tc.expected {
				t.Errorf("CalcConfidence(..., %v) = %v, want %v", mapping, got, tc.expected)
			}
		})
	}
}