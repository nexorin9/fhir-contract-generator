package mapper

import (
	"fmt"
	"strings"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// resourceChainRules defines which resources a given field spans across.
// A LabResult field may trigger both LabResult AND DiagnosticReport/Observation.
var resourceChainRules = map[string][]ResourceType{
	// LabResult → DiagnosticReport chain
	"lab_code":              {ResourceTypeLabResult, ResourceTypeDiagnosticReport},
	"lab_value":             {ResourceTypeLabResult, ResourceTypeObservation},
	"lab_unit":              {ResourceTypeLabResult, ResourceTypeObservation},
	"reference_range":       {ResourceTypeLabResult, ResourceTypeObservation},
	"abnormal_flag":         {ResourceTypeLabResult, ResourceTypeObservation},
	"report_conclusion":     {ResourceTypeDiagnosticReport, ResourceTypeObservation},
	"specimen_id":           {ResourceTypeSpecimen, ResourceTypeDiagnosticReport},
	"collected_time":        {ResourceTypeSpecimen, ResourceTypeDiagnosticReport},
	"report_code":           {ResourceTypeDiagnosticReport, ResourceTypeObservation},
	"report_status":         {ResourceTypeDiagnosticReport, ResourceTypeObservation},
	"interpretation":        {ResourceTypeObservation, ResourceTypeLabResult},
	"effective_time":        {ResourceTypeObservation, ResourceTypeLabResult, ResourceTypeDiagnosticReport},
	"code":                  {ResourceTypeObservation, ResourceTypeLabResult},
	"value":                 {ResourceTypeObservation, ResourceTypeLabResult},
	"value_quantity":        {ResourceTypeObservation, ResourceTypeLabResult},
	"data_absent_reason":    {ResourceTypeObservation, ResourceTypeLabResult},
}

// HasRelatedResource returns true if the field triggers multi-resource chaining.
func HasRelatedResource(fieldName string) bool {
	norm := normalizeFieldName(fieldName)
	_, ok := resourceChainRules[norm]
	return ok
}

// ResolveResourceChain determines which FHIR resources a field should map to.
// Falls back to single resource if no chain rule matches.
func ResolveResourceChain(field parser.Field) []ResourceType {
	norm := normalizeFieldName(field.Name)

	if chain, ok := resourceChainRules[norm]; ok {
		return chain
	}

	// Fallback: resolve based on primary mapping
	primaryRule, err := LookupRule(norm, strings.ToLower(strings.TrimSpace(field.Type)))
	if err != nil {
		return []ResourceType{}
	}
	return []ResourceType{primaryRule.TargetResource}
}

// LinkMappings generates linked FieldMappings across a chain of resources.
// When a field spans multiple resources, this creates mappings for each.
func LinkMappings(primaryMapping FieldMapping, chainResources []ResourceType) ([]FieldMapping, error) {
	if len(chainResources) == 0 {
		return []FieldMapping{primaryMapping}, nil
	}

	var linked []FieldMapping

	// Primary mapping first
	linked = append(linked, primaryMapping)

	for _, res := range chainResources {
		if res == primaryMapping.TargetResource {
			continue // skip duplicate
		}
		linkedMapping, err := newLinkedMapping(primaryMapping, res)
		if err != nil {
			// Degrade: skip this resource, continue with others
			continue
		}
		linked = append(linked, linkedMapping)
	}

	if len(linked) == 1 {
		// Only primary was added — no real chain happened
		return linked, fmt.Errorf("linkage failed: no additional resources generated for %s", primaryMapping.SourceField)
	}

	return linked, nil
}

// newLinkedMapping creates a secondary mapping for a different resource.
func newLinkedMapping(primary FieldMapping, targetResource ResourceType) (FieldMapping, error) {
	if !targetResource.IsValid() {
		return FieldMapping{}, fmt.Errorf("invalid target resource: %s", targetResource)
	}

	// Find the corresponding field name for the target resource
	targetField := resolveTargetField(primary.SourceField, targetResource)

	// Confidence is one level lower for linked mappings
	linkedConfidence := max(ConfidenceNone, primary.Confidence-1)

	return FieldMapping{
		SourceField:    primary.SourceField,
		TargetResource: targetResource,
		TargetField:    targetField,
		Confidence:     linkedConfidence,
		ValidationRule: fmt.Sprintf("linked from %s via resource chain", primary.TargetResource),
	}, nil
}

// resolveTargetField maps a source field name to the appropriate FHIR field
// for a specific target resource type.
func resolveTargetField(sourceField string, targetResource ResourceType) string {
	// Cross-resource field mapping table
	crossResourceMap := map[string]map[ResourceType]string{
		"lab_code": {
			ResourceTypeDiagnosticReport: "result[0].code.coding[0].code",
			ResourceTypeObservation:       "code.coding[0].code",
		},
		"lab_value": {
			ResourceTypeObservation: "value.string",
		},
		"lab_unit": {
			ResourceTypeObservation: "value.quantity.unit",
		},
		"abnormal_flag": {
			ResourceTypeObservation: "interpretation[0].coding[0].code",
		},
		"interpretation": {
			ResourceTypeLabResult: "interpretation[0].coding[0].code",
		},
		"effective_time": {
			ResourceTypeLabResult:         "effective.dateTime",
			ResourceTypeDiagnosticReport: "effective.dateTime",
		},
		"code": {
			ResourceTypeLabResult: "code.coding[0].code",
		},
		"value": {
			ResourceTypeLabResult: "value.string",
		},
		"value_quantity": {
			ResourceTypeLabResult: "value.quantity.value",
		},
		"specimen_id": {
			ResourceTypeDiagnosticReport: "specimen[0].reference",
		},
		"collected_time": {
			ResourceTypeDiagnosticReport: "specimen[0].reference",
		},
		"report_code": {
			ResourceTypeObservation: "code.coding[0].code",
		},
		"report_status": {
			ResourceTypeObservation: "status",
		},
		"reference_range": {
			ResourceTypeObservation: "referenceRange.text",
		},
		"report_conclusion": {
			ResourceTypeObservation: "conclusion",
		},
	}

	normSource := normalizeFieldName(sourceField)

	if resMap, ok := crossResourceMap[normSource]; ok {
		if field, ok := resMap[targetResource]; ok {
			return field
		}
	}

	// Default fallback: try to use same field name
	return fmt.Sprintf("result[0].%s", sourceField)
}

// max returns the larger of two ConfidenceScore values.
func max(a, b ConfidenceScore) ConfidenceScore {
	if a > b {
		return a
	}
	return b
}