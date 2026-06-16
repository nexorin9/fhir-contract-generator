package mapper

import (
	"testing"
)

func TestGetMappingRules(t *testing.T) {
	rules := GetMappingRules(ResourceTypePatient)
	if len(rules) == 0 {
		t.Error("expected at least one Patient rule, got 0")
	}
	for _, r := range rules {
		if r.TargetResource != ResourceTypePatient {
			t.Errorf("expected Patient resource, got %s", r.TargetResource)
		}
	}
}

func TestGetMappingRulesObservation(t *testing.T) {
	rules := GetMappingRules(ResourceTypeObservation)
	if len(rules) < 4 {
		t.Errorf("expected at least 4 Observation rules, got %d", len(rules))
	}
}

func TestLookupRule(t *testing.T) {
	rule, err := LookupRule("code", "string")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if rule == nil {
		t.Fatal("expected rule, got nil")
	}
	if rule.TargetResource != ResourceTypeObservation {
		t.Errorf("expected Observation, got %s", rule.TargetResource)
	}
}

func TestLookupRuleUnknownField(t *testing.T) {
	_, err := LookupRule("unknown_field_xyz", "string")
	if err == nil {
		t.Error("expected error for unknown field, got nil")
	}
}

func TestLookupRuleCaseInsensitive(t *testing.T) {
	rule, err := LookupRule("CODE", "STRING")
	if err != nil {
		t.Errorf("lookup should be case-insensitive: %v", err)
	}
	if rule == nil {
		t.Fatal("expected rule for uppercase input")
	}
}

func TestAddCustomRule(t *testing.T) {
	initialCount := len(mappingRules)
	custom := MappingRule{
		ID:             "custom001",
		SourceField:    "custom_field",
		SourceType:     "string",
		TargetResource: ResourceTypePatient,
		TargetField:    "identifier.system",
		CodeSystem:     "http://custom.system",
		Description:   "Custom rule",
	}
	err := AddCustomRule(custom)
	if err != nil {
		t.Errorf("unexpected error adding custom rule: %v", err)
	}
	if len(mappingRules) != initialCount+1 {
		t.Errorf("expected %d rules, got %d", initialCount+1, len(mappingRules))
	}
}

func TestAddCustomRuleEmptySourceField(t *testing.T) {
	custom := MappingRule{
		ID:             "bad001",
		SourceField:    "",
		TargetResource: ResourceTypePatient,
		TargetField:    "identifier.system",
	}
	err := AddCustomRule(custom)
	if err == nil {
		t.Error("expected error for empty source field, got nil")
	}
}

func TestAddCustomRuleEmptyTargetResource(t *testing.T) {
	custom := MappingRule{
		ID:             "bad002",
		SourceField:    "some_field",
		TargetResource: "",
		TargetField:    "identifier.system",
	}
	err := AddCustomRule(custom)
	if err == nil {
		t.Error("expected error for empty target resource, got nil")
	}
}

func TestAllRules(t *testing.T) {
	rules := AllRules()
	if len(rules) < 20 {
		t.Errorf("expected at least 20 rules, got %d", len(rules))
	}
}

func TestGetRuleByID(t *testing.T) {
	rule, err := GetRuleByID("pat001")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if rule == nil {
		t.Fatal("expected rule, got nil")
	}
	if rule.SourceField != "patient_id" {
		t.Errorf("expected patient_id, got %s", rule.SourceField)
	}
}

func TestGetRuleByIDNotFound(t *testing.T) {
	_, err := GetRuleByID("nonexistent_id")
	if err == nil {
		t.Error("expected error for nonexistent ID, got nil")
	}
}

func TestClearCustomRules(t *testing.T) {
	custom := MappingRule{
		ID:             "temp001",
		SourceField:    "temp_field",
		SourceType:     "string",
		TargetResource: ResourceTypePatient,
		TargetField:    "identifier.system",
		Description:   "Temp rule",
	}
	AddCustomRule(custom)
	ClearCustomRules()
	found := false
	for _, r := range mappingRules {
		if r.ID == "temp001" {
			found = true
			break
		}
	}
	if found {
		t.Error("expected temp001 to be removed after ClearCustomRules")
	}
}