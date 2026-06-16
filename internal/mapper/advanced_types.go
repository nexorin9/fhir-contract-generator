package mapper

import (
	"fmt"
	"strings"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// CodeableConceptMapping represents a mapping to a FHIR CodeableConcept complex type
type CodeableConceptMapping struct {
	SourceField     string
	Codings         []CodingMapping
	Text            string
	Confidence     ConfidenceScore
	CodeSystemHint  string // Inferred LOINC/SNOMED/local
	DisplayHint    string // Inferred or LLM-assisted display value
}

// CodingMapping represents a mapping to a FHIR Coding complex type
type CodingMapping struct {
	SourceField   string
	System       string       // URI of the code system (e.g. http://loinc.org)
	Code         string       // The code value
	Display      string       // Human-readable display for the code
	Confidence   ConfidenceScore
	CodeSystem   string       // Short name: LOINC, SNOMED-CT, local
}

// QuantityMapping represents a mapping to a FHIR Quantity complex type
type QuantityMapping struct {
	SourceField    string
	Value         string      // Numeric value as string
	Unit          string      // UCUM unit string
	System        string      // Code system URI (typically http://unitsofmeasure.org)
	Code          string      // Coded unit
	Display       string      // Human-readable unit display
	Confidence    ConfidenceScore
}

// codeSystemRegistry maps short names to FHIR system URIs
var codeSystemRegistry = map[string]string{
	"loinc":     "http://loinc.org",
	"snomed":    "http://snomed.info/sct",
	"snomed-ct": "http://snomed.info/sct",
	"local":     "http://example.org/fhir/codesystems/local",
	"ucum":      "http://unitsofmeasure.org",
	"v3":        "http://terminology.hl7.org/CodeSystem/v3-",
	"v2":        "http://terminology.hl7.org/CodeSystem/v2-",
	"rxnorm":    "http://www.nlm.nih.gov/research/umls/rxnorm",
	"icd10":     "http://hl7.org/fhir/sid/icd-10",
	"icd9":      "http://hl7.org/fhir/sid/icd-9",
}

// discoverCodeSystem infers the code system from field name, value, or type
func discoverCodeSystem(fieldName, fieldValue, fieldType string) string {
	fieldNameLower := strings.ToLower(fieldName)

	// Keyword-based detection
	if strings.Contains(fieldNameLower, "loinc") || strings.Contains(fieldValue, "LP") {
		return codeSystemRegistry["loinc"]
	}
	if strings.Contains(fieldNameLower, "snomed") || strings.Contains(fieldNameLower, "sct") {
		return codeSystemRegistry["snomed"]
	}
	if strings.Contains(fieldNameLower, "icd") {
		if strings.Contains(fieldNameLower, "icd10") || strings.Contains(fieldNameLower, "icd_10") {
			return codeSystemRegistry["icd10"]
		}
		return codeSystemRegistry["icd9"]
	}
	if strings.Contains(fieldNameLower, "rxnorm") || strings.Contains(fieldNameLower, "drug") {
		return codeSystemRegistry["rxnorm"]
	}
	if strings.Contains(fieldNameLower, "status") && fieldType == "code" {
		return codeSystemRegistry["v3"] + "ObservationStatus"
	}
	if strings.Contains(fieldNameLower, "interpretation") {
		return codeSystemRegistry["v3"] + "ObservationInterpretation"
	}

	// Default to local code system
	return codeSystemRegistry["local"]
}

// MapToCodeableConcept maps a source field to a FHIR CodeableConcept structure.
// A CodeableConcept contains zero or more Codings plus a free-text "text" field.
func MapToCodeableConcept(field parser.Field) (CodeableConceptMapping, error) {
	if field.Name == "" {
		return CodeableConceptMapping{}, fmt.Errorf("field name cannot be empty for CodeableConcept mapping")
	}

	normalizedName := normalizeFieldName(field.Name)
	normalizedType := strings.ToLower(strings.TrimSpace(field.Type))

	// Infer code system from field metadata
	codeSystemHint := discoverCodeSystem(normalizedName, field.Description, normalizedType)

	// Generate display hint from description (Chinese → FHIR display)
	displayHint := field.Description
	if displayHint == "" {
		displayHint = field.Name
	}

	// Check if this field type supports CodeableConcept
	supportsCodeableConcept := isCodeableConceptType(normalizedName, normalizedType)

	var codings []CodingMapping
	if supportsCodeableConcept {
		// Try to create a Coding from this field
		coding, err := MapToCoding(field)
		if err == nil {
			codings = append(codings, coding)
		}
	}

	confidence := ConfidenceMedium
	if len(codings) > 0 {
		confidence = ConfidenceHigh
	}

	return CodeableConceptMapping{
		SourceField:    field.Name,
		Codings:        codings,
		Text:           displayHint,
		Confidence:     confidence,
		CodeSystemHint: codeSystemHint,
		DisplayHint:    displayHint,
	}, nil
}

// MapToCoding maps a source field to a FHIR Coding structure.
// A Coding is the basic building block of CodeableConcept.
func MapToCoding(field parser.Field) (CodingMapping, error) {
	if field.Name == "" {
		return CodingMapping{}, fmt.Errorf("field name cannot be empty for Coding mapping")
	}

	normalizedName := normalizeFieldName(field.Name)
	normalizedType := strings.ToLower(strings.TrimSpace(field.Type))

	// Determine the code system
	codeSystem := discoverCodeSystem(normalizedName, field.Description, normalizedType)
	codeSystemShort := resolveCodeSystemShort(codeSystem)

	// Extract the code value — use normalized field name as code if no direct rule
	code := extractCodeValue(field)

	// Build display value
	display := buildCodingDisplay(field)

	// Determine confidence based on rule match
	confidence := calculateCodingConfidence(normalizedName, normalizedType, codeSystemShort)

	return CodingMapping{
		SourceField: field.Name,
		System:      codeSystem,
		Code:        code,
		Display:     display,
		Confidence:  confidence,
		CodeSystem:  codeSystemShort,
	}, nil
}

// MapToQuantity maps a source field to a FHIR Quantity structure.
// A Quantity has value, unit, system, and code components.
func MapToQuantity(field parser.Field) (QuantityMapping, error) {
	if field.Name == "" {
		return QuantityMapping{}, fmt.Errorf("field name cannot be empty for Quantity mapping")
	}

	normalizedName := normalizeFieldName(field.Name)
	normalizedType := strings.ToLower(strings.TrimSpace(field.Type))

	// Check if this field is quantity-compatible
	if !isQuantityType(normalizedName, normalizedType) {
		return QuantityMapping{}, fmt.Errorf("field %q (type %q) is not compatible with Quantity mapping", field.Name, field.Type)
	}

	// Extract value — try field value first, otherwise field name
	value := field.Description
	if value == "" {
		value = field.Name
	}

	// Extract unit from field name or description
	unit := extractUnit(normalizedName, field.Description)

	// UCUM system for units
	system := codeSystemRegistry["ucum"]
	code := unit

	// Build display
	display := buildQuantityDisplay(field, unit)

	confidence := calculateQuantityConfidence(normalizedName, normalizedType, unit)

	return QuantityMapping{
		SourceField: field.Name,
		Value:       value,
		Unit:        unit,
		System:      system,
		Code:        code,
		Display:     display,
		Confidence:  confidence,
	}, nil
}

// isCodeableConceptType determines if a field name/type is suitable for CodeableConcept
func isCodeableConceptType(fieldName, fieldType string) bool {
	codeableKeywords := []string{
		"code", "status", "type", "class", "category",
		"method", "mode", "priority", "severity", "stage",
		"gender", "race", "ethnicity", "relationship",
	}

	for _, kw := range codeableKeywords {
		if strings.Contains(fieldName, kw) {
			return true
		}
	}
	return fieldType == "code" || fieldType == "string"
}

// isQuantityType determines if a field name/type is suitable for Quantity
func isQuantityType(fieldName, fieldType string) bool {
	quantityKeywords := []string{
		"value", "quantity", "amount", "concentration",
		"rate", "ratio", "percentage", "score",
		"count", "duration", "length", "weight", "height",
	}

	for _, kw := range quantityKeywords {
		if strings.Contains(fieldName, kw) {
			return true
		}
	}

	compatibleTypes := []string{"number", "decimal", "quantity", "integer", "ratio"}
	for _, t := range compatibleTypes {
		if fieldType == t {
			return true
		}
	}
	return false
}

// resolveCodeSystemShort converts a URI to short name
// Prefers longer key matches (snomed-ct over snomed) for accuracy
func resolveCodeSystemShort(uri string) string {
	var bestMatch string
	var bestLen int
	for short, fullURI := range codeSystemRegistry {
		if strings.Contains(uri, fullURI) || strings.Contains(fullURI, uri) {
			if len(short) > bestLen {
				bestMatch = short
				bestLen = len(short)
			}
		}
	}
	if bestLen > 0 {
		return strings.ToUpper(bestMatch)
	}
	// Fallback: extract last path segment
	parts := strings.Split(uri, "/")
	if len(parts) > 0 {
		return strings.ToUpper(parts[len(parts)-1])
	}
	return "UNKNOWN"
}

// extractCodeValue extracts the code value from a field
func extractCodeValue(field parser.Field) string {
	normalizedName := normalizeFieldName(field.Name)

	// Try rule lookup first
	rule, err := LookupRule(normalizedName, strings.ToLower(strings.TrimSpace(field.Type)))
	if err == nil {
		// Use target field path segment as hint
		parts := strings.Split(rule.TargetField, ".")
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
	}

	// Fallback: use normalized field name
	return normalizedName
}

// buildCodingDisplay builds a human-readable display for a Coding
func buildCodingDisplay(field parser.Field) string {
	if field.Description != "" {
		return field.Description
	}
	return field.Name
}

// buildQuantityDisplay builds a human-readable display for a Quantity
func buildQuantityDisplay(field parser.Field, unit string) string {
	if field.Description != "" {
		return fmt.Sprintf("%s %s", field.Description, unit)
	}
	return fmt.Sprintf("%s [%s]", field.Name, unit)
}

// extractUnit extracts the unit from field name or description
func extractUnit(fieldName, description string) string {
	// Common unit patterns
	unitPatterns := []string{
		"mg/dl", "mmol/l", "g/l", "kg", "cm", "mm",
		"mL", "L", "dL", "mL/h", "bpm", "mmHg",
		"%", "10^9/L", "10^12/L", "g/dL",
	}

	combined := strings.ToLower(fieldName + " " + description)
	for _, pattern := range unitPatterns {
		if strings.Contains(combined, pattern) {
			return pattern
		}
	}

	// Default unit
	return "1"
}

// calculateCodingConfidence determines confidence for a Coding mapping
func calculateCodingConfidence(fieldName, fieldType, codeSystem string) ConfidenceScore {
	// Exact keyword match
	codeableKeywords := []string{"code", "status", "type", "class", "gender"}
	for _, kw := range codeableKeywords {
		if strings.Contains(fieldName, kw) {
			if codeSystem != "LOCAL" {
				return ConfidenceHigh
			}
			return ConfidenceMedium
		}
	}

	// Code system specific
	if codeSystem == "LOINC" || codeSystem == "SNOMED" {
		return ConfidenceHigh
	}

	if fieldType == "code" {
		return ConfidenceMedium
	}

	return ConfidenceLow
}

// calculateQuantityConfidence determines confidence for a Quantity mapping
func calculateQuantityConfidence(fieldName, fieldType, unit string) ConfidenceScore {
	if unit == "" || unit == "1" {
		return ConfidenceLow
	}

	quantityKeywords := []string{"value", "quantity", "amount", "concentration", "rate"}
	for _, kw := range quantityKeywords {
		if strings.Contains(fieldName, kw) {
			return ConfidenceHigh
		}
	}

	if fieldType == "number" || fieldType == "decimal" {
		return ConfidenceMedium
	}

	return ConfidenceLow
}

// GetAllCodeSystems returns all registered code systems
func GetAllCodeSystems() map[string]string {
	result := make(map[string]string)
	for k, v := range codeSystemRegistry {
		result[k] = v
	}
	return result
}