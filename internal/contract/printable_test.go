package contract

import (
	"strings"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

func makeTestMappings() []mapper.FieldMapping {
	return []mapper.FieldMapping{
		{SourceField: "patient_id", TargetResource: mapper.ResourceTypePatient, TargetField: "Patient.id", Confidence: mapper.ConfidenceHigh, ValidationRule: "must be non-empty"},
		{SourceField: "lab_code", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.code", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
		{SourceField: "result_value", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.value", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
		{SourceField: "unknown_field", TargetResource: mapper.ResourceTypeObservation, TargetField: "Observation.status", Confidence: mapper.ConfidenceNone, ValidationRule: ""},
	}
}

func TestGeneratePrintableHTML_Empty(t *testing.T) {
	_, err := GeneratePrintableHTML([]mapper.FieldMapping{}, PrintableOptions{})
	if err == nil {
		t.Error("expected error for empty mappings, got nil")
	}
}

func TestGeneratePrintableHTML_Basic(t *testing.T) {
	mappings := makeTestMappings()
	opts := PrintableOptions{
		HospitalName:  "测试医院",
		DocTitle:     "FHIR契约测试",
		PageSize:     "A4",
		ShowChecklist: false,
	}
	html, err := GeneratePrintableHTML(mappings, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if html == "" {
		t.Fatal("generated HTML is empty")
	}

	// Hospital name should appear in the document
	if !strings.Contains(html, "测试医院") {
		t.Error("HTML output should contain hospital name")
	}
	// Document title should appear
	if !strings.Contains(html, "FHIR契约测试") {
		t.Error("HTML output should contain document title")
	}
	// Print CSS should include @page rule
	if !strings.Contains(html, "@page") {
		t.Error("HTML should contain @page print rule")
	}
	// Print header element should exist
	if !strings.Contains(html, "print-header") {
		t.Error("HTML should contain print-header element")
	}
	// Print footer should exist
	if !strings.Contains(html, "print-footer") {
		t.Error("HTML should contain print-footer element")
	}
}

func TestGeneratePrintableHTML_WithChecklist(t *testing.T) {
	mappings := makeTestMappings()
	opts := PrintableOptions{
		HospitalName:  "信息科测试医院",
		ShowChecklist: true,
	}
	html, err := GeneratePrintableHTML(mappings, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "审核清单") {
		t.Error("HTML should contain checklist section when ShowChecklist=true")
	}
	if !strings.Contains(html, "checkAll") {
		t.Error("HTML should contain checkAll JS function for checklist")
	}
	// Each mapping should have a checkbox
	if !strings.Contains(html, `type="checkbox"`) {
		t.Error("HTML should contain checkbox inputs for each row")
	}
}

func TestGeneratePrintableHTML_Pagination(t *testing.T) {
	// Generate many mappings to test pagination
	var manyMappings []mapper.FieldMapping
	for i := 0; i < 50; i++ {
		manyMappings = append(manyMappings, mapper.FieldMapping{
			SourceField:   "field_" + string(rune('A'+i%26)),
			TargetResource: mapper.ResourceTypeObservation,
			TargetField:   "Observation.component[" + string(rune('0'+i%10)) + "].value",
			Confidence:    mapper.ConfidenceHigh,
		})
	}
	html, err := GeneratePrintableHTML(manyMappings, PrintableOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Verify page-break-inside: avoid is present
	if !strings.Contains(html, "page-break-inside: avoid") {
		t.Error("HTML should contain page-break-inside: avoid for pagination")
	}
	// Verify thead is set to display:table-header-group for print
	if !strings.Contains(html, "display: table-header-group") {
		t.Error("HTML should force table header to repeat on each printed page")
	}
}

func TestGeneratePrintableHTML_LetterPageSize(t *testing.T) {
	mappings := makeTestMappings()
	opts := PrintableOptions{PageSize: "Letter"}
	html, err := GeneratePrintableHTML(mappings, opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(html, "Letter") {
		t.Error("HTML should contain Letter page size in @page rule")
	}
}

func TestExportChecklist_Empty(t *testing.T) {
	_, err := ExportChecklist([]mapper.FieldMapping{}, "测试医院")
	if err == nil {
		t.Error("expected error for empty mappings, got nil")
	}
}

func TestExportChecklist_Basic(t *testing.T) {
	mappings := makeTestMappings()
	html, err := ExportChecklist(mappings, "测试医院")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if html == "" {
		t.Fatal("generated checklist HTML is empty")
	}
	if !strings.Contains(html, "契约审核清单") {
		t.Error("checklist should contain title")
	}
	if !strings.Contains(html, "测试医院") {
		t.Error("checklist should contain hospital name")
	}
	// JS functions should be present
	if !strings.Contains(html, "checkAll") || !strings.Contains(html, "toggleAll") {
		t.Error("checklist should contain JS interaction functions")
	}
	// Each row should have a checkbox
	if !strings.Contains(html, `id="cb0"`) {
		t.Error("checklist should contain row checkbox with id")
	}
	// Audit notes column should be present
	if !strings.Contains(html, "审核备注") {
		t.Error("checklist should contain audit notes column")
	}
}

func TestExportChecklist_SummaryCounts(t *testing.T) {
	mappings := makeTestMappings()
	html, err := ExportChecklist(mappings, "医保办测试")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should contain summary counts
	if !strings.Contains(html, "高置信度:") {
		t.Error("checklist should contain high-confidence count")
	}
	if !strings.Contains(html, "中置信度:") {
		t.Error("checklist should contain medium-confidence count")
	}
}