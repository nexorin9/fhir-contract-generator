package mapper

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ValidationResult contains the result of FHIR R4 validation
type ValidationResult struct {
	Valid   bool
	Errors  []ValidationError
	Warnings []ValidationWarning
}

// ValidationError represents a FHIR validation error
type ValidationError struct {
	Field   string
	Message string
}

// ValidationWarning represents a FHIR validation warning
type ValidationWarning struct {
	Field   string
	Message string
}

// fhirRequiredFields maps each resource type to its required top-level fields
// Reference: FHIR R4 spec - Resource definitions
var fhirRequiredFields = map[ResourceType][]string{
	ResourceTypePatient:           {"resourceType", "id"},
	ResourceTypeObservation:       {"resourceType", "id", "status", "code"},
	ResourceTypeLabResult:         {"resourceType", "id", "status", "code"},
	ResourceTypeDiagnosticReport: {"resourceType", "id", "status", "code"},
	ResourceTypeSpecimen:          {"resourceType", "id"},
	ResourceTypeOrganization:     {"resourceType", "id", "name"},
	ResourceTypePractitioner:      {"resourceType", "id"},
	ResourceTypeDevice:            {"resourceType", "id", "deviceName"},
}

// fhirRequiredCodings maps certain fields to their required Coding subfields
// LOINC codes require system to be present
var fhirRequiredCodings = map[string]bool{
	"code.coding":         true,
	"result.coding":       true,
	"specimen.coding":     true,
	"observation.coding":  true,
}

// ValidateResource validates a FHIR R4 JSON resource.
// Returns ValidationResult with errors and warnings.
// If the validation library is unavailable, returns a result with Warnings only
// and sets Valid to true (degraded mode).
func ValidateResource(resource []byte) (ValidationResult, error) {
	var result ValidationResult
	result.Valid = true

	// Attempt to parse as JSON first
	var raw json.RawMessage
	if err := json.Unmarshal(resource, &raw); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: fmt.Sprintf("invalid JSON: %v", err),
		})
		return result, nil
	}

	// Decode into a generic map for inspection
	var doc map[string]interface{}
	if err := json.Unmarshal(resource, &doc); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "$",
			Message: fmt.Sprintf("cannot decode JSON: %v", err),
		})
		return result, nil
	}

	// Step 1: Check resourceType is present and valid
	resourceType, ok := doc["resourceType"].(string)
	if !ok || resourceType == "" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "resourceType",
			Message: "resourceType is required and must be a non-empty string",
		})
		return result, nil
	}

	// Validate resourceType is one we know
	rt := ResourceType(resourceType)
	if !rt.IsValid() && resourceType != "Bundle" && resourceType != "DomainResource" {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:   "resourceType",
			Message: fmt.Sprintf("unrecognized resource type %q; skipping field-level validation", resourceType),
		})
		return result, nil
	}

	// Step 2: Check required fields for known resource types
	if requiredFields, exists := fhirRequiredFields[rt]; exists {
		for _, field := range requiredFields {
			if !fieldExists(doc, field) {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   field,
					Message: fmt.Sprintf("required field %q is missing for %s", field, resourceType),
				})
			}
		}
	}

	// Step 3: Validate primitive fields don't contain illegal FHIR characters
	validatePrimitiveValues(doc, "", &result)

	// Step 4: Validate Coding structures if present
	validateCodings(doc, "", &result)

	return result, nil
}

// fieldExists checks if a field exists in the document (supports dot notation)
func fieldExists(doc map[string]interface{}, path string) bool {
	parts := strings.Split(path, ".")
	current := doc
	for i, part := range parts {
		val, ok := current[part]
		if !ok {
			return false
		}
		if i == len(parts)-1 {
			return val != nil && val != ""
		}
		mapVal, ok := val.(map[string]interface{})
		if !ok {
			return false
		}
		current = mapVal
	}
	return false
}

// validatePrimitiveValues recursively validates that string values don't contain
// FHIR-forbidden characters and checks nested structures
func validatePrimitiveValues(doc map[string]interface{}, prefix string, result *ValidationResult) {
	for key, val := range doc {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}

		switch v := val.(type) {
		case string:
			if containsIllegalChars(v) {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   path,
					Message: fmt.Sprintf("value contains FHIR-forbidden characters (<>\"'\\): %q", truncateString(v, 50)),
				})
			}
		case map[string]interface{}:
			validatePrimitiveValues(v, path, result)
		case []interface{}:
			for i, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					validatePrimitiveValues(itemMap, fmt.Sprintf("%s[%d]", path, i), result)
				}
			}
		}
	}
}

// validateCodings validates Coding structures within the document
func validateCodings(doc map[string]interface{}, prefix string, result *ValidationResult) {
	for key, val := range doc {
		path := key
		if prefix != "" {
			path = prefix + "." + key
		}

		switch v := val.(type) {
		case map[string]interface{}:
			// Check if this looks like a Coding
			if coding, ok := v["coding"]; ok {
				validateCodingArray(coding, path+".coding", result)
			}
			validateCodings(v, path, result)
		case []interface{}:
			for i, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					if coding, ok := itemMap["coding"]; ok {
						validateCodingArray(coding, fmt.Sprintf("%s[%d].coding", path, i), result)
					}
					validateCodings(itemMap, fmt.Sprintf("%s[%d]", path, i), result)
				}
			}
		}
	}
}

// validateCodingArray validates an array of Coding elements
func validateCodingArray(codingVal interface{}, path string, result *ValidationResult) {
	codingArray, ok := codingVal.([]interface{})
	if !ok {
		return
	}

	// Check if this coding requires system (LOINC-like codes)
	requiresSystem := fhirRequiredCodings[strings.TrimSuffix(path, ".coding")]

	for i, item := range codingArray {
		coding, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		codingPath := fmt.Sprintf("%s[%d]", path, i)

		// If system is required but missing, flag it
		if requiresSystem {
			if _, hasSystem := coding["system"]; !hasSystem {
				result.Warnings = append(result.Warnings, ValidationWarning{
					Field:   codingPath + ".system",
					Message: fmt.Sprintf("Coding at %s is missing 'system' field which is recommended for标准的 code systems", codingPath),
				})
			}
		}

		// Validate code value if present
		if code, ok := coding["code"].(string); ok {
			if code == "" {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   codingPath + ".code",
					Message: "Coding.code must not be an empty string",
				})
			}
			if containsIllegalChars(code) {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   codingPath + ".code",
					Message: fmt.Sprintf("Coding.code contains FHIR-forbidden characters"),
				})
			}
		}

		// Validate display if present
		if display, ok := coding["display"].(string); ok {
			if containsIllegalChars(display) {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   codingPath + ".display",
					Message: "Coding.display contains FHIR-forbidden characters",
				})
			}
		}
	}
}

// ValidateMappings validates a list of FieldMappings for FHIR R4 compliance.
// Returns ValidationResult with errors and warnings.
func ValidateMappings(mappings []FieldMapping) (ValidationResult, error) {
	var result ValidationResult
	result.Valid = true

	if len(mappings) == 0 {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:   "mappings",
			Message: "no mappings provided for validation",
		})
		return result, nil
	}

	// Group mappings by resource type
	resourceMappings := make(map[ResourceType][]FieldMapping)
	for _, m := range mappings {
		resourceMappings[m.TargetResource] = append(resourceMappings[m.TargetResource], m)
	}

	// Validate each resource type's mappings
	for rt, fieldMappings := range resourceMappings {
		// Check required fields are mapped
		if requiredFields, exists := fhirRequiredFields[rt]; exists {
			mappedFields := make(map[string]bool)
			for _, m := range fieldMappings {
				mappedFields[m.TargetField] = true
			}

			for _, required := range requiredFields {
				if !mappedFields[required] {
					result.Warnings = append(result.Warnings, ValidationWarning{
						Field:   string(rt),
						Message: fmt.Sprintf("recommended required field %q is not mapped for %s", required, rt),
					})
				}
			}
		}

		// Validate individual field mappings
		for _, m := range fieldMappings {
			if m.SourceField == "" {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   string(rt),
					Message: "mapping has empty SourceField",
				})
			}
			if m.TargetField == "" {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   string(rt),
					Message: "mapping has empty TargetField",
				})
			}
			if m.Confidence == ConfidenceNone {
				result.Warnings = append(result.Warnings, ValidationWarning{
					Field:   m.SourceField,
					Message: fmt.Sprintf("field %q has no confidence score; may need manual review", m.SourceField),
				})
			}
		}
	}

	return result, nil
}

// GetValidationErrors extracts error messages from a ValidationResult
func GetValidationErrors(result ValidationResult) []string {
	var errors []string
	for _, e := range result.Errors {
		errors = append(errors, fmt.Sprintf("[%s] %s", e.Field, e.Message))
	}
	return errors
}

// GetValidationWarnings extracts warning messages from a ValidationResult
func GetValidationWarnings(result ValidationResult) []string {
	var warnings []string
	for _, w := range result.Warnings {
		warnings = append(warnings, fmt.Sprintf("[%s] %s", w.Field, w.Message))
	}
	return warnings
}

// truncateString truncates a string to maxLen characters
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}