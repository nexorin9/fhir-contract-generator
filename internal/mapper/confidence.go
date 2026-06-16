package mapper

import (
	"strings"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// ConfidenceScore represents the confidence level of a field mapping
type ConfidenceScore int

const (
	ConfidenceNone   ConfidenceScore = 0
	ConfidenceLow    ConfidenceScore = 1
	ConfidenceMedium ConfidenceScore = 2
	ConfidenceHigh   ConfidenceScore = 3
)

// GetConfidenceLabel returns the string label for a confidence score
func GetConfidenceLabel(score ConfidenceScore) string {
	switch score {
	case ConfidenceHigh:
		return "HIGH"
	case ConfidenceMedium:
		return "MEDIUM"
	case ConfidenceLow:
		return "LOW"
	case ConfidenceNone:
		return "NONE"
	default:
		return "UNKNOWN"
	}
}

// GetConfidenceReasons returns a list of reasons explaining why this confidence score was assigned
func GetConfidenceReasons(score ConfidenceScore) []string {
	switch score {
	case ConfidenceHigh:
		return []string{
			"Exact field name match in rule library",
			"Data type compatible with FHIR target field",
			"No transformation required",
		}
	case ConfidenceMedium:
		return []string{
			"Field name similar to known mapping pattern",
			"Data type requires minor transformation",
			"Code system inferred from field metadata",
		}
	case ConfidenceLow:
		return []string{
			"No direct rule match found",
			"Field name requires fuzzy matching",
			"Data type conversion may be lossy",
			"Requires human expert review",
		}
	case ConfidenceNone:
		return []string{
			"No matching rule in library",
			"Unknown or unsupported field type",
			"Cannot determine FHIR target resource",
			"Manual mapping required",
		}
	default:
		return []string{"Unknown confidence score"}
	}
}

// IsValid checks if the confidence score is valid
func (cs ConfidenceScore) IsValid() bool {
	return cs >= ConfidenceNone && cs <= ConfidenceHigh
}

// CalcConfidence calculates the confidence score for a field mapping.
func CalcConfidence(field parser.Field, mapping FieldMapping) ConfidenceScore {
	return mapping.Confidence
}

// CalcConfidenceFromRule calculates confidence based on rule matching characteristics.
func CalcConfidenceFromRule(fieldName, fieldType, ruleName, ruleType string) ConfidenceScore {
	fnNorm := normalizeFieldName(fieldName)
	ftNorm := strings.ToLower(strings.TrimSpace(fieldType))
	rlNorm := normalizeFieldName(ruleName)
	rtNorm := strings.ToLower(strings.TrimSpace(ruleType))

	// Exact match on both name and type
	if fnNorm == rlNorm && ftNorm == rtNorm {
		return ConfidenceHigh
	}

	// Same name, compatible type
	if fnNorm == rlNorm && isTypeCompatible(ftNorm, rtNorm) {
		return ConfidenceHigh
	}

	// Similar name, same type
	if isNameSimilar(fnNorm, rlNorm) && ftNorm == rtNorm {
		return ConfidenceMedium
	}

	// Same name, different type
	if fnNorm == rlNorm && ftNorm != rtNorm {
		return ConfidenceMedium
	}

	// Similar name, different or incompatible type
	if isNameSimilar(fnNorm, rlNorm) && !isTypeCompatible(ftNorm, rtNorm) {
		return ConfidenceLow
	}

	// No meaningful match
	return ConfidenceNone
}

// isNameSimilar checks if two field names are similar (normalized comparison).
func isNameSimilar(name1, name2 string) bool {
	if name1 == name2 {
		return true
	}
	if len(name1) > 2 && len(name2) > 2 {
		if strings.Contains(name1, name2) || strings.Contains(name2, name1) {
			return true
		}
	}
	return false
}

// isTypeCompatible checks if two types are compatible for FHIR mapping.
func isTypeCompatible(sourceType, targetType string) bool {
	compatMap := map[string][]string{
		"string":   {"string", "code", "id", "oid", "uuid", "uri", "markdown", "base64Binary"},
		"integer":  {"integer", "positiveInt", "unsignedInt", "count"},
		"number":   {"number", "decimal", "quantity", "ratio"},
		"boolean":  {"boolean"},
		"datetime": {"dateTime", "date", "time", "instant", "age", "duration", "period"},
	}

	if sourceType == targetType {
		return true
	}

	if targets, ok := compatMap[sourceType]; ok {
		for _, t := range targets {
			if t == targetType {
				return true
			}
		}
	}

	return false
}