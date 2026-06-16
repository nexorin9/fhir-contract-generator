package mapper

import (
	"fmt"
	"log"
	"strings"
	"unicode"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// fhirIllegalChars are characters not allowed in FHIR string values.
// Reference: FHIR R4 spec - String type restrictions
var fhirIllegalChars = []rune{'<', '>', '"', '\'', '\\'}

// containsIllegalChars checks if s contains any FHIR-forbidden characters.
func containsIllegalChars(s string) bool {
	for _, r := range s {
		for _, illegal := range fhirIllegalChars {
			if r == illegal {
				return true
			}
		}
	}
	return false
}

// sanitizeFieldValue escapes FHIR-illegal characters in a string.
// Per FHIR R4 spec, these characters must be escaped in string contexts.
// We escape < > " ' \ using XML entity equivalents.
func sanitizeFieldValue(s string) string {
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case '<':
			sb.WriteString("&lt;")
		case '>':
			sb.WriteString("&gt;")
		case '"':
			sb.WriteString("&quot;")
		case '\'':
			sb.WriteString("&apos;")
		case '\\':
			sb.WriteString("\\\\")
		default:
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

// normalizeFieldName normalizes a field name: trim whitespace and lowercase.
func normalizeFieldName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// MapField maps a single parser.Field to a FHIR FieldMapping.
// It handles empty field names, empty descriptions, illegal characters,
// unknown mapping types, and field name normalization.
func MapField(field parser.Field) (FieldMapping, error) {
	// Step 1: Empty field name -> error
	if field.Name == "" {
		return FieldMapping{}, fmt.Errorf("field name cannot be empty")
	}

	// Step 2: Normalize field name (trim whitespace, lowercase)
	normalizedName := normalizeFieldName(field.Name)

	// Step 3: Empty description -> log warning but continue
	if field.Description == "" {
		log.Printf("[WARNING] Field %q has no description; mapping may be imprecise\n", field.Name)
	}

	// Step 4: Check for FHIR-illegal characters in description
	if containsIllegalChars(field.Description) {
		// Reject if description contains illegal chars — sanitization would alter meaning
		return FieldMapping{}, fmt.Errorf("field description for %q contains FHIR-forbidden characters (<>\"') and cannot be safely mapped", field.Name)
	}

	// Also check name for illegal chars (after normalization, before lookup)
	if containsIllegalChars(field.Name) {
		return FieldMapping{}, fmt.Errorf("field name %q contains FHIR-forbidden characters (<>\"'\\)", field.Name)
	}

	// Step 5: Normalize type (trim whitespace)
	normalizedType := strings.ToLower(strings.TrimSpace(field.Type))

	// Step 6: Look up a mapping rule
	rule, err := LookupRule(normalizedName, normalizedType)
	if err != nil {
		// Fallback: if input YAML already has a Mapping hint, use it directly
		if field.Mapping != "" {
			mapping := FieldMapping{
				SourceField:    field.Name,
				TargetResource: parseResourceFromMapping(field.Mapping),
				TargetField:    field.Mapping,
				Confidence:     ConfidenceMedium,
				ValidationRule: "input-provided mapping (fallback from YAML mapping hint)",
			}
			return mapping, nil
		}
		// Unknown mapping type — return error with suggestion
		suggestion := suggestSimilarFields(normalizedName)
		return FieldMapping{}, fmt.Errorf("no mapping rule for field %q (type %q)%s", field.Name, field.Type, suggestion)
	}

	// Step 7: Determine confidence based on rule match quality
	confidence := determineConfidence(normalizedName, normalizedType, rule)

	// Step 8: Build the field mapping
	mapping := FieldMapping{
		SourceField:    field.Name,
		TargetResource: rule.TargetResource,
		TargetField:    rule.TargetField,
		Confidence:     confidence,
		ValidationRule: rule.Description,
	}

	return mapping, nil
}

// determineConfidence calculates confidence score for a field mapping.
func determineConfidence(fieldName, fieldType string, rule *MappingRule) ConfidenceScore {
	// Exact match on both field name and type = HIGH
	if strings.ToLower(rule.SourceField) == fieldName && strings.ToLower(rule.SourceType) == fieldType {
		return ConfidenceHigh
	}
	// Exact field name match but type differs = MEDIUM
	if strings.ToLower(rule.SourceField) == fieldName {
		return ConfidenceMedium
	}
	// Partial similarity = LOW
	return ConfidenceLow
}

// suggestSimilarFields provides suggestions for similar field names.
func suggestSimilarFields(fieldName string) string {
	allRules := AllRules()
	var similar []string
	for _, r := range allRules {
		if levenshteinDistance(fieldName, strings.ToLower(r.SourceField)) <= 2 {
			similar = append(similar, r.SourceField)
			if len(similar) >= 3 {
				break
			}
		}
	}
	if len(similar) > 0 {
		return fmt.Sprintf("; did you mean: %s?", strings.Join(similar, ", "))
	}
	return ""
}

// parseResourceFromMapping extracts FHIR ResourceType from a mapping string.
// e.g., "DiagnosticReport.identifier" -> ResourceTypeDiagnosticReport
func parseResourceFromMapping(mapping string) ResourceType {
	if idx := strings.Index(mapping, "."); idx > 0 {
		resourceName := mapping[:idx]
		rt := ResourceType(resourceName)
		if rt.IsValid() {
			return rt
		}
	}
	return ResourceTypePatient // fallback
}

// levenshteinDistance calculates the Levenshtein distance between two strings.
func levenshteinDistance(a, b string) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}

	aLower := []rune(a)
	bLower := []rune(b)

	matrix := make([][]int, len(aLower)+1)
	for i := range matrix {
		matrix[i] = make([]int, len(bLower)+1)
		matrix[i][0] = i
	}
	for j := range matrix[0] {
		matrix[0][j] = j
	}

	for i := 1; i <= len(aLower); i++ {
		for j := 1; j <= len(bLower); j++ {
			cost := 0
			if aLower[i-1] != bLower[j-1] {
				cost = 1
			}
			matrix[i][j] = min(
				matrix[i-1][j]+1,       // deletion
				matrix[i][j-1]+1,       // insertion
				matrix[i-1][j-1]+cost,  // substitution
			)
		}
	}
	return matrix[len(aLower)][len(bLower)]
}

func min(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}

// IsPrintableASCII checks if a string contains only printable ASCII characters.
func IsPrintableASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII || r < 32 && r != '\t' {
			return false
		}
	}
	return true
}