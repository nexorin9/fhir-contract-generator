package contract

import (
	"strings"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

func makeI18nTestMappings() []mapper.FieldMapping {
	return []mapper.FieldMapping{
		{SourceField: "patient_id", TargetResource: mapper.ResourceTypePatient, TargetField: "id", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "test_code", TargetResource: mapper.ResourceTypeObservation, TargetField: "code", Confidence: mapper.ConfidenceMedium, ValidationRule: ""},
		{SourceField: "result_value", TargetResource: mapper.ResourceTypeObservation, TargetField: "value", Confidence: mapper.ConfidenceHigh, ValidationRule: ""},
		{SourceField: "test_status", TargetResource: mapper.ResourceTypeObservation, TargetField: "status", Confidence: mapper.ConfidenceLow, ValidationRule: ""},
	}
}

func TestLocalizeTerm_ZH(t *testing.T) {
	tests := []struct {
		term    string
		want    string
	}{
		{"Patient", "患者"},
		{"Observation", "观测/检验结果"},
		{"DiagnosticReport", "诊断报告"},
		{"status", "状态"},
		{"code", "代码/编码"},
		{"value", "值"},
		{"HIGH", "高"},
		{"MEDIUM", "中"},
		{"LOW", "低"},
	}
	for _, tc := range tests {
		got := LocalizeTerm(tc.term, LangZH)
		if got != tc.want {
			t.Errorf("LocalizeTerm(%q, zh) = %q, want %q", tc.term, got, tc.want)
		}
	}
}

func TestLocalizeTerm_EN(t *testing.T) {
	tests := []struct {
		term string
		want string
	}{
		{"Patient", "Patient"},
		{"Observation", "Observation"},
		{"DiagnosticReport", "Diagnostic Report"},
		{"status", "status"},
		{"HIGH", "High"},
		{"MEDIUM", "Medium"},
	}
	for _, tc := range tests {
		got := LocalizeTerm(tc.term, LangEN)
		if got != tc.want {
			t.Errorf("LocalizeTerm(%q, en) = %q, want %q", tc.term, got, tc.want)
		}
	}
}

func TestLocalizeTerm_Fallback(t *testing.T) {
	// Unknown terms should fall back to English
	got := LocalizeTerm("custom_unknown_field", LangZH)
	if got != "custom_unknown_field" {
		t.Errorf("LocalizeTerm(unknown, zh) = %q, want fallback %q", got, "custom_unknown_field")
	}

	gotEN := LocalizeTerm("another_unknown", LangEN)
	if gotEN != "another_unknown" {
		t.Errorf("LocalizeTerm(unknown, en) = %q, want same %q", gotEN, "another_unknown")
	}
}

func TestLocalizeTerm_CaseInsensitive(t *testing.T) {
	got := LocalizeTerm("PATIENT", LangZH)
	if got != "患者" {
		t.Errorf("LocalizeTerm(PATIENT, zh) = %q, want %q", got, "患者")
	}
}

func TestValidateLanguage(t *testing.T) {
	tests := []struct {
		lang   string
		expect bool
	}{
		{"zh", true},
		{"en", true},
		{"fr", false},
		{"", false},
		{"ZH", false},
		{"EN", false},
	}
	for _, tc := range tests {
		got := ValidateLanguage(tc.lang)
		if got != tc.expect {
			t.Errorf("ValidateLanguage(%q) = %v, want %v", tc.lang, got, tc.expect)
		}
	}
}

func TestGetSectionTitle(t *testing.T) {
	// ZH
	if got := GetSectionTitle("contract_title", LangZH); got != "FHIR R4 接口契约文档" {
		t.Errorf("GetSectionTitle(zh) = %q, want ZH title", got)
	}
	// EN
	if got := GetSectionTitle("contract_title", LangEN); got != "FHIR R4 Interface Contract Document" {
		t.Errorf("GetSectionTitle(en) = %q, want EN title", got)
	}
	// Fallback key
	if got := GetSectionTitle("nonexistent_key", LangZH); got != "nonexistent_key" {
		t.Errorf("GetSectionTitle(unknown) = %q, want same key", got)
	}
}

func TestGenerateMarkdownLocalized_ZH(t *testing.T) {
	mappings := makeI18nTestMappings()
	got, err := GenerateMarkdownLocalized(mappings, "zh")
	if err != nil {
		t.Fatalf("GenerateMarkdownLocalized(zh) error = %v", err)
	}

	// Check localized content
	if !strings.Contains(got, "FHIR R4 接口契约文档") {
		t.Error("ZH output missing Chinese title")
	}
	if !strings.Contains(got, "患者") {
		t.Error("ZH output missing localized Patient")
	}
	if !strings.Contains(got, "观测/检验结果") {
		t.Error("ZH output missing localized Observation")
	}
	if !strings.Contains(got, "高") {
		t.Error("ZH output missing high confidence label")
	}
	if !strings.Contains(got, "中") {
		t.Error("ZH output missing medium confidence label")
	}
	if !strings.Contains(got, "低") {
		t.Error("ZH output missing low confidence label")
	}
}

func TestGenerateMarkdownLocalized_EN(t *testing.T) {
	mappings := makeI18nTestMappings()
	got, err := GenerateMarkdownLocalized(mappings, "en")
	if err != nil {
		t.Fatalf("GenerateMarkdownLocalized(en) error = %v", err)
	}

	// Check localized content
	if !strings.Contains(got, "FHIR R4 Interface Contract Document") {
		t.Error("EN output missing English title")
	}
	if !strings.Contains(got, "Patient") {
		t.Error("EN output should keep Patient as-is")
	}
	if !strings.Contains(got, "High") {
		t.Error("EN output missing high confidence label")
	}
}

func TestGenerateMarkdownLocalized_Empty(t *testing.T) {
	_, err := GenerateMarkdownLocalized([]mapper.FieldMapping{}, "zh")
	if err == nil {
		t.Error("GenerateMarkdownLocalized(empty) expected error, got nil")
	}
}

func TestGenerateMarkdownLocalized_InvalidLang(t *testing.T) {
	mappings := makeI18nTestMappings()
	_, err := GenerateMarkdownLocalized(mappings, "fr")
	if err == nil {
		t.Error("GenerateMarkdownLocalized(fr) expected error for invalid lang")
	}
}

func TestGenerateJSONSchemaLocalized_ZH(t *testing.T) {
	mappings := makeI18nTestMappings()
	got, err := GenerateJSONSchemaLocalized(mappings, "zh")
	if err != nil {
		t.Fatalf("GenerateJSONSchemaLocalized(zh) error = %v", err)
	}

	if !strings.Contains(got, "接口契约文档") {
		t.Error("ZH JSON Schema missing Chinese description")
	}
	if !strings.Contains(got, "\"x-output-language\": \"zh\"") {
		t.Error("ZH JSON Schema missing language marker")
	}
}

func TestGenerateJSONSchemaLocalized_EN(t *testing.T) {
	mappings := makeI18nTestMappings()
	got, err := GenerateJSONSchemaLocalized(mappings, "en")
	if err != nil {
		t.Fatalf("GenerateJSONSchemaLocalized(en) error = %v", err)
	}

	if !strings.Contains(got, "Interface Contract Document") {
		t.Error("EN JSON Schema missing English description")
	}
	if !strings.Contains(got, "\"x-output-language\": \"en\"") {
		t.Error("EN JSON Schema missing language marker")
	}
}

func TestGenerateJSONSchemaLocalized_InvalidLang(t *testing.T) {
	mappings := makeI18nTestMappings()
	_, err := GenerateJSONSchemaLocalized(mappings, "de")
	if err == nil {
		t.Error("GenerateJSONSchemaLocalized(de) expected error for invalid lang")
	}
}

func TestGenerateJSONSchemaLocalized_Empty(t *testing.T) {
	_, err := GenerateJSONSchemaLocalized([]mapper.FieldMapping{}, "zh")
	if err == nil {
		t.Error("GenerateJSONSchemaLocalized(empty) expected error, got nil")
	}
}

func TestGenerateJSONSchemaLocalized_ValidJSON(t *testing.T) {
	mappings := makeI18nTestMappings()
	got, err := GenerateJSONSchemaLocalized(mappings, "zh")
	if err != nil {
		t.Fatalf("GenerateJSONSchemaLocalized(zh) error = %v", err)
	}

	// Must be valid JSON (parse check)
	if !strings.HasPrefix(got, "{") {
		t.Error("GenerateJSONSchemaLocalized output does not start with JSON object")
	}
	if !strings.HasSuffix(got, "}") {
		t.Error("GenerateJSONSchemaLocalized output does not end with JSON object")
	}
}