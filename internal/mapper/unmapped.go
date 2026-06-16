package mapper

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// ClassifyUnmapped classifies unmapped fields by reason.
// It compares original fields against successful mappings to identify
// which fields were not mapped, then classifies each by reason.
func ClassifyUnmapped(fields []parser.Field, mappings []FieldMapping) UnmappedReport {
	// Build a set of successfully mapped source field names
	mappedNames := make(map[string]bool)
	for _, m := range mappings {
		mappedNames[m.SourceField] = true
	}

	// Find unmapped fields and classify by reason
	var unmappedFields []FieldMapping
	byReason := make(map[UnmappedReason][]FieldMapping)

	for _, field := range fields {
		if mappedNames[field.Name] {
			continue // already mapped
		}

		// Determine reason for unmapped
		reason := classifyFieldReason(field)
		fm := FieldMapping{
			SourceField: field.Name,
		}
		unmappedFields = append(unmappedFields, fm)
		byReason[reason] = append(byReason[reason], fm)
	}

	summary := GenerateUnmappedSummary(UnmappedReport{
		Fields:     unmappedFields,
		ByReason:   byReason,
		TotalCount: len(unmappedFields),
	})

	return UnmappedReport{
		Fields:     unmappedFields,
		ByReason:   byReason,
		Summary:    summary,
		TotalCount: len(unmappedFields),
	}
}

// classifyFieldReason determines the reason a field could not be mapped.
func classifyFieldReason(field parser.Field) UnmappedReason {
	// EXPLICIT_IGNORE: field name starts with "_" or "ignore" or "skip"
	lowerName := strings.ToLower(field.Name)
	if strings.HasPrefix(lowerName, "_") ||
		strings.HasPrefix(lowerName, "ignore") ||
		strings.HasPrefix(lowerName, "skip") ||
		strings.Contains(lowerName, "deprecated") {
		return UnmappedReasonExplicitIgnore
	}

	// REQUIRES_HUMAN: description suggests ambiguity — check before type,
	// since a known type (e.g. "string") may still need human review
	lowerDesc := strings.ToLower(field.Description)
	if strings.Contains(lowerDesc, "待定") ||
		strings.Contains(lowerDesc, "待审核") ||
		strings.Contains(lowerDesc, "需人工") ||
		strings.Contains(lowerDesc, "未确定") ||
		strings.Contains(lowerDesc, "ambiguous") {
		return UnmappedReasonRequiresHuman
	}

	// TYPE_MISMATCH: field has a type that exists but doesn't match any rule
	normalizedType := strings.ToLower(strings.TrimSpace(field.Type))
	knownTypes := map[string]bool{
		"string": true, "number": true, "integer": true, "boolean": true,
		"date": true, "datetime": true, "time": true, "code": true,
		"quantity": true, "ratio": true, "annotation": true,
	}
	if knownTypes[normalizedType] {
		// Type is known, but field name didn't match any rule
		return UnmappedReasonUnknownField
	}

	// UNKNOWN_FIELD: field name not in any rule
	return UnmappedReasonUnknownField
}

// GetUnmappedByReason returns all unmapped fields matching the given reason.
func GetUnmappedByReason(report UnmappedReport, reason UnmappedReason) []FieldMapping {
	if report.ByReason == nil {
		// Rebuild from Fields if ByReason not populated
		var result []FieldMapping
		for _, fm := range report.Fields {
			if _, ok := report.ByReason[reason]; ok {
				for _, r := range report.ByReason[reason] {
					if r.SourceField == fm.SourceField {
						result = append(result, fm)
						break
					}
				}
			}
		}
		return result
	}
	return report.ByReason[reason]
}

// GenerateUnmappedSummary generates a human-readable summary of the unmapped report.
func GenerateUnmappedSummary(report UnmappedReport) string {
	if report.TotalCount == 0 {
		return "All fields were successfully mapped. No unmapped fields."
	}

	var lines []string
	lines = append(lines, fmt.Sprintf("Unmapped Fields Report (%d total):", report.TotalCount))

	reasonLabels := map[UnmappedReason]string{
		UnmappedReasonUnknownField:   "Unknown Field (no matching rule)",
		UnmappedReasonTypeMismatch:   "Type Mismatch (type doesn't match any rule)",
		UnmappedReasonRequiresHuman:  "Requires Human Review (ambiguous/unknown type)",
		UnmappedReasonExplicitIgnore: "Explicitly Ignored (marked as deprecated/skip)",
	}

	for _, reason := range []UnmappedReason{
		UnmappedReasonUnknownField,
		UnmappedReasonTypeMismatch,
		UnmappedReasonRequiresHuman,
		UnmappedReasonExplicitIgnore,
	} {
		fields := GetUnmappedByReason(report, reason)
		if len(fields) == 0 {
			continue
		}
		label := reasonLabels[reason]
		lines = append(lines, fmt.Sprintf("\n## %s (%d):", label, len(fields)))
		for _, fm := range fields {
			lines = append(lines, fmt.Sprintf("  - %s", fm.SourceField))
		}
	}

	return strings.Join(lines, "\n")
}

// ExportUnmappedReportJSON exports the unmapped report as JSON.
func ExportUnmappedReportJSON(report UnmappedReport) ([]byte, error) {
	type exportReport struct {
		TotalCount int                       `json:"total_count"`
		Summary    string                   `json:"summary"`
		ByReason   map[string][]string       `json:"by_reason"`
		Fields     []string                  `json:"fields"`
	}

	byReason := make(map[string][]string)
	for reason, mappings := range report.ByReason {
		var names []string
		for _, m := range mappings {
			names = append(names, m.SourceField)
		}
		byReason[string(reason)] = names
	}

	var fieldNames []string
	for _, fm := range report.Fields {
		fieldNames = append(fieldNames, fm.SourceField)
	}

	er := exportReport{
		TotalCount: report.TotalCount,
		Summary:    report.Summary,
		ByReason:   byReason,
		Fields:     fieldNames,
	}

	return json.MarshalIndent(er, "", "  ")
}