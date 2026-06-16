package mapper

import (
	"fmt"
	"strings"
)

// MappingRule defines a single FHIR field mapping rule
type MappingRule struct {
	ID             string
	SourceField    string
	SourceType     string
	TargetResource ResourceType
	TargetField    string
	CodeSystem     string // e.g. LOINC, SNOMED, local
	Description   string
}

// mappingRules is the internal rule registry
var mappingRules []MappingRule

func init() {
	// Register base rules
	mappingRules = append(mappingRules, baseRules()...)
}

func baseRules() []MappingRule {
	return []MappingRule{
		// Patient resource rules
		{ID: "pat001", SourceField: "patient_id", SourceType: "string", TargetResource: ResourceTypePatient, TargetField: "identifier.value", CodeSystem: "local", Description: "Patient identifier"},
		{ID: "pat002", SourceField: "patient_name", SourceType: "string", TargetResource: ResourceTypePatient, TargetField: "name[0].text", CodeSystem: "", Description: "Patient full name"},
		{ID: "pat003", SourceField: "gender", SourceType: "string", TargetResource: ResourceTypePatient, TargetField: "gender", CodeSystem: "", Description: "Patient gender"},
		{ID: "pat004", SourceField: "birth_date", SourceType: "date", TargetResource: ResourceTypePatient, TargetField: "birthDate", CodeSystem: "", Description: "Patient date of birth"},
		{ID: "pat005", SourceField: "phone", SourceType: "string", TargetResource: ResourceTypePatient, TargetField: "telecom[0].value", CodeSystem: "", Description: "Patient phone"},
		{ID: "pat006", SourceField: "address", SourceType: "string", TargetResource: ResourceTypePatient, TargetField: "address[0].text", CodeSystem: "", Description: "Patient address"},

		// Observation resource rules
		{ID: "obs001", SourceField: "code", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "code.coding[0].code", CodeSystem: "LOINC", Description: "Observation code"},
		{ID: "obs002", SourceField: "value", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "value.string", CodeSystem: "", Description: "Observation value"},
		{ID: "obs003", SourceField: "value_quantity", SourceType: "number", TargetResource: ResourceTypeObservation, TargetField: "value.quantity.value", CodeSystem: "", Description: "Observation quantity value"},
		{ID: "obs004", SourceField: "unit", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "value.quantity.unit", CodeSystem: "", Description: "Observation unit"},
		{ID: "obs005", SourceField: "status", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "status", CodeSystem: "", Description: "Observation status"},
		{ID: "obs006", SourceField: "effective_time", SourceType: "datetime", TargetResource: ResourceTypeObservation, TargetField: "effective.dateTime", CodeSystem: "", Description: "Observation effective time"},
		{ID: "obs007", SourceField: "data_absent_reason", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "dataAbsentReason.coding[0].code", CodeSystem: "FHIR", Description: "Data absent reason"},
		{ID: "obs008", SourceField: "interpretation", SourceType: "string", TargetResource: ResourceTypeObservation, TargetField: "interpretation[0].coding[0].code", CodeSystem: "v3.ObservationInterpretation", Description: "Interpretation"},

		// LabResult resource rules
		{ID: "lab001", SourceField: "lab_code", SourceType: "string", TargetResource: ResourceTypeLabResult, TargetField: "code.coding[0].code", CodeSystem: "LOINC", Description: "Lab test code"},
		{ID: "lab002", SourceField: "lab_value", SourceType: "string", TargetResource: ResourceTypeLabResult, TargetField: "value.string", CodeSystem: "", Description: "Lab result value"},
		{ID: "lab003", SourceField: "lab_unit", SourceType: "string", TargetResource: ResourceTypeLabResult, TargetField: "value.quantity.unit", CodeSystem: "", Description: "Lab result unit"},
		{ID: "lab004", SourceField: "reference_range", SourceType: "string", TargetResource: ResourceTypeLabResult, TargetField: "referenceRange.text", CodeSystem: "", Description: "Reference range"},
		{ID: "lab005", SourceField: "abnormal_flag", SourceType: "string", TargetResource: ResourceTypeLabResult, TargetField: "interpretation[0].coding[0].code", CodeSystem: "v3.ObservationInterpretation", Description: "Abnormal flag"},

		// DiagnosticReport resource rules
		{ID: "diag001", SourceField: "report_code", SourceType: "string", TargetResource: ResourceTypeDiagnosticReport, TargetField: "code.coding[0].code", CodeSystem: "LOINC", Description: "Diagnostic report code"},
		{ID: "diag002", SourceField: "report_status", SourceType: "string", TargetResource: ResourceTypeDiagnosticReport, TargetField: "status", CodeSystem: "", Description: "Report status"},
		{ID: "diag003", SourceField: "report_date", SourceType: "datetime", TargetResource: ResourceTypeDiagnosticReport, TargetField: "effective.dateTime", CodeSystem: "", Description: "Report effective date"},
		{ID: "diag004", SourceField: "report_conclusion", SourceType: "string", TargetResource: ResourceTypeDiagnosticReport, TargetField: "conclusion", CodeSystem: "", Description: "Report conclusion"},
		{ID: "diag005", SourceField: "specimen_id", SourceType: "string", TargetResource: ResourceTypeDiagnosticReport, TargetField: "specimen[0].reference", CodeSystem: "", Description: "Specimen reference"},

		// Specimen resource rules
		{ID: "spec001", SourceField: "specimen_type", SourceType: "string", TargetResource: ResourceTypeSpecimen, TargetField: "type.coding[0].code", CodeSystem: "SNOMED-CT", Description: "Specimen type"},
		{ID: "spec002", SourceField: "collected_time", SourceType: "datetime", TargetResource: ResourceTypeSpecimen, TargetField: "collection.collected.dateTime", CodeSystem: "", Description: "Collection time"},
		{ID: "spec003", SourceField: "container_id", SourceType: "string", TargetResource: ResourceTypeSpecimen, TargetField: "container[0].identifier.value", CodeSystem: "local", Description: "Container identifier"},
	}
}

// GetMappingRules returns all mapping rules for a given resource type
func GetMappingRules(resourceType ResourceType) []MappingRule {
	var rules []MappingRule
	for _, r := range mappingRules {
		if r.TargetResource == resourceType {
			rules = append(rules, r)
		}
	}
	return rules
}

// LookupRule looks up a mapping rule by field name and type.
// If fieldType is empty, matches by field name only (type-agnostic lookup).
func LookupRule(fieldName string, fieldType string) (*MappingRule, error) {
	fieldName = strings.ToLower(strings.TrimSpace(fieldName))
	fieldType = strings.ToLower(strings.TrimSpace(fieldType))
	for _, r := range mappingRules {
		if strings.ToLower(r.SourceField) == fieldName {
			if fieldType == "" || strings.ToLower(r.SourceType) == fieldType {
				return &r, nil
			}
		}
	}
	return nil, fmt.Errorf("no mapping rule found for field %q type %q", fieldName, fieldType)
}

// AddCustomRule adds a custom mapping rule to the registry
func AddCustomRule(rule MappingRule) error {
	if rule.SourceField == "" {
		return fmt.Errorf("custom rule source field cannot be empty")
	}
	if rule.TargetResource == "" {
		return fmt.Errorf("custom rule target resource cannot be empty")
	}
	if rule.TargetField == "" {
		return fmt.Errorf("custom rule target field cannot be empty")
	}
	mappingRules = append(mappingRules, rule)
	return nil
}

// AllRules returns all registered mapping rules
func AllRules() []MappingRule {
	return mappingRules
}

// GetRuleByID returns a rule by its ID
func GetRuleByID(id string) (*MappingRule, error) {
	for _, r := range mappingRules {
		if r.ID == id {
			return &r, nil
		}
	}
	return nil, fmt.Errorf("rule with ID %q not found", id)
}

// ClearCustomRules resets to only base rules (useful for testing)
func ClearCustomRules() {
	mappingRules = baseRules()
}