package mapper

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// SystemType represents the LIS/PACS system type
type SystemType string

const (
	SystemTypeLIS SystemType = "LIS"
	SystemTypePACS SystemType = "PACS"
)

// BenchmarkField is an extended Field with benchmark metadata
type BenchmarkField struct {
	parser.Field
	System         SystemType `json:"system" yaml:"system"`
	Category       string     `json:"category" yaml:"category"` // normal / boundary / edge_case
	ExpectedMapped bool       `json:"expected_mapped" yaml:"expected_mapped"`
	Notes          string     `json:"notes,omitempty" yaml:"notes,omitempty"`
}

// GenerateBenchmarkFields generates 'count' synthetic benchmark fields for the given system
func GenerateBenchmarkFields(count int, system SystemType) []BenchmarkField {
	var fields []BenchmarkField

	if system == SystemTypeLIS {
		fields = generateLISFields()
	} else {
		fields = generatePACSFields()
	}

	// If count > available, cycle through (for benchmark stress testing)
	if count <= len(fields) {
		return fields[:count]
	}
	result := make([]BenchmarkField, count)
	for i := 0; i < count; i++ {
		result[i] = fields[i%len(fields)]
	}
	return result
}

// GenerateNormalFields generates normal (expected-to-map) fields
func GenerateNormalFields(system SystemType) []BenchmarkField {
	if system == SystemTypeLIS {
		return generateLISNormalFields()
	}
	return generatePACSNormalFields()
}

// GenerateBoundaryFields generates boundary case fields (empty/missing description, special chars)
func GenerateBoundaryFields(system SystemType) []BenchmarkField {
	if system == SystemTypeLIS {
		return generateLISBoundaryFields()
	}
	return generatePACSBoundaryFields()
}

// GenerateEdgeCaseFields generates edge case fields (unknown types, illegal input)
func GenerateEdgeCaseFields(system SystemType) []BenchmarkField {
	if system == SystemTypeLIS {
		return generateLISEdgeCaseFields()
	}
	return generatePACSEdgeCaseFields()
}

// ExportBenchmarkFields exports benchmark fields to a YAML file
func ExportBenchmarkFields(fields []BenchmarkField, path string) error {
	data, err := yaml.Marshal(fields)
	if err != nil {
		return fmt.Errorf("failed to marshal benchmark fields: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write benchmark file: %w", err)
	}
	return nil
}

// --- LIS field generators ---

func generateLISFields() []BenchmarkField {
	normal := generateLISNormalFields()
	boundary := generateLISBoundaryFields()
	edge := generateLISEdgeCaseFields()
	return append(append(normal, boundary...), edge...)
}

func generateLISNormalFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "test_code", Type: "string", Description: "LIS test code identifier", Mapping: "Observation.code"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "test_name", Type: "string", Description: "LIS test name", Mapping: "Observation.code.text"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "result_value", Type: "string", Description: "LIS result value string", Mapping: "Observation.value.string"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "result_quantity", Type: "number", Description: "LIS numeric result", Mapping: "Observation.value.quantity.value"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "result_unit", Type: "string", Description: "Unit of measurement", Mapping: "Observation.value.quantity.unit"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "reference_range_low", Type: "number", Description: "Reference range lower bound", Mapping: "Observation.referenceRange.low"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "reference_range_high", Type: "number", Description: "Reference range upper bound", Mapping: "Observation.referenceRange.high"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "specimen_type", Type: "string", Description: "Specimen type (blood/urine/etc)", Mapping: "Specimen.type"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "collection_time", Type: "datetime", Description: "Specimen collection timestamp", Mapping: "Specimen.collection.collected.dateTime"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "abnormal_flag", Type: "string", Description: "Abnormal result flag", Mapping: "Observation.interpretation[0].coding[0].code"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "lab_section", Type: "string", Description: "Laboratory section/department", Mapping: "Observation.category[0].coding[0].code"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "instrument_id", Type: "string", Description: "Analyzer instrument identifier", Mapping: "Observation.device.reference"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "patient_id", Type: "string", Description: "Patient identifier", Mapping: "Observation.subject.reference"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "report_status", Type: "string", Description: "Lab report status", Mapping: "Observation.status"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "performing_lab", Type: "string", Description: "Performing laboratory name", Mapping: "Observation.performer[0].display"}, System: SystemTypeLIS, Category: "normal", ExpectedMapped: true},
	}
}

func generateLISBoundaryFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "result_with_space", Type: "string", Description: "Result value with surrounding whitespace", Mapping: ""}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: false, Notes: "Whitespace-only difference; rules should normalize"},
		{Field: parser.Field{Name: "loinc_code", Type: "string", Description: "LOINC code for the test", Mapping: "Observation.code.coding[0].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "snomed_code", Type: "string", Description: "SNOMED CT code", Mapping: "Observation.code.coding[0].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "local_code", Type: "string", Description: "Laboratory-specific local code", Mapping: "Observation.code.coding[1].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true, Notes: "May need custom code system mapping"},
		{Field: parser.Field{Name: "result_flag_h", Type: "string", Description: "Result flag: H (high)", Mapping: "Observation.interpretation[0].coding[0].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "result_flag_l", Type: "string", Description: "Result flag: L (low)", Mapping: "Observation.interpretation[0].coding[0].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "result_flag_c", Type: "string", Description: "Result flag: C (critical)", Mapping: "Observation.interpretation[0].coding[0].code"}, System: SystemTypeLIS, Category: "boundary", ExpectedMapped: true},
	}
}

func generateLISEdgeCaseFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "empty_field", Type: "string", Description: "", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Empty name; parser should reject"},
		{Field: parser.Field{Name: "unknown_field_type", Type: "custom_type", Description: "Field with unknown type system", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Unknown type not in compat map"},
		{Field: parser.Field{Name: "test_code", Type: "string", Description: "LIS test code identifier", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: true, Notes: "Name collision with PACS field; systems must be namespace-aware"},
		{Field: parser.Field{Name: "<script>alert</script>", Type: "string", Description: "Field name with HTML special characters", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Illegal chars should be rejected or escaped"},
		{Field: parser.Field{Name: "VeryLongFieldNameThatExceedsTypicalNamingConventionsAndMayCauseDisplayIssuesInNarrowColumns", Type: "string", Description: "Extremely long field name for boundary testing", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Long name > 100 chars"},
		{Field: parser.Field{Name: "測試字段", Type: "string", Description: "Field name with Unicode characters", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Non-ASCII field name"},
		{Field: parser.Field{Name: "result_value", Type: "string", Description: "Result value", Mapping: "Observation.value.string"}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: true, Notes: "Duplicate name from PACS; needs system context"},
		{Field: parser.Field{Name: "duplicate_field_name", Type: "string", Description: "First occurrence of duplicate name", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false},
		{Field: parser.Field{Name: "duplicate_field_name", Type: "integer", Description: "Second occurrence with different type", Mapping: ""}, System: SystemTypeLIS, Category: "edge_case", ExpectedMapped: false, Notes: "Duplicate field name with different type; parser should flag"},
	}
}

// --- PACS field generators ---

func generatePACSFields() []BenchmarkField {
	normal := generatePACSNormalFields()
	boundary := generatePACSBoundaryFields()
	edge := generatePACSEdgeCaseFields()
	return append(append(normal, boundary...), edge...)
}

func generatePACSNormalFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "study_uid", Type: "string", Description: "DICOM Study Instance UID", Mapping: "ImagingStudy.uid"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "series_uid", Type: "string", Description: "DICOM Series Instance UID", Mapping: "ImagingStudy.series.uid"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "sop_instance_uid", Type: "string", Description: "DICOM SOP Instance UID", Mapping: "ImagingStudy.series.instance.uid"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "modality", Type: "string", Description: "DICOM modality (CT/MR/US/etc)", Mapping: "ImagingStudy.series.modality.coding[0].code"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "body_part", Type: "string", Description: "Body part examined", Mapping: "ImagingStudy.series.bodySite.coding[0].code"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "study_date", Type: "datetime", Description: "Study date and time", Mapping: "ImagingStudy.started"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "radiologist_name", Type: "string", Description: "Reporting radiologist name", Mapping: "ImagingStudy.interpreter[0].display"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "study_description", Type: "string", Description: "Study description", Mapping: "ImagingStudy.description"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "institution_name", Type: "string", Description: "Institution/hospital name", Mapping: "ImagingStudy.performer[0].actor.display"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
		{Field: parser.Field{Name: "patient_id", Type: "string", Description: "Patient identifier", Mapping: "ImagingStudy.subject.reference"}, System: SystemTypePACS, Category: "normal", ExpectedMapped: true},
	}
}

func generatePACSBoundaryFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "dicom_modality_code", Type: "string", Description: "DICOM modality code (0018,0060)", Mapping: "ImagingStudy.series.modality.coding[0].code"}, System: SystemTypePACS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "study_status", Type: "string", Description: "Study status (available/archived)", Mapping: "ImagingStudy.status"}, System: SystemTypePACS, Category: "boundary", ExpectedMapped: true},
		{Field: parser.Field{Name: "series_count", Type: "integer", Description: "Number of series in study", Mapping: "ImagingStudy.series.length"}, System: SystemTypePACS, Category: "boundary", ExpectedMapped: true},
	}
}

func generatePACSEdgeCaseFields() []BenchmarkField {
	return []BenchmarkField{
		{Field: parser.Field{Name: "", Type: "string", Description: "Empty field name", Mapping: ""}, System: SystemTypePACS, Category: "edge_case", ExpectedMapped: false, Notes: "Empty name should be rejected"},
		{Field: parser.Field{Name: "unknown_pacs_field", Type: "unknown_type", Description: "Field with unmapped type", Mapping: ""}, System: SystemTypePACS, Category: "edge_case", ExpectedMapped: false},
		{Field: parser.Field{Name: "result_value", Type: "string", Description: "Generic result field shared with LIS", Mapping: ""}, System: SystemTypePACS, Category: "edge_case", ExpectedMapped: false, Notes: "Name collides with LIS; context-dependent"},
		{Field: parser.Field{Name: "フィールド名", Type: "string", Description: "Japanese Unicode field name", Mapping: ""}, System: SystemTypePACS, Category: "edge_case", ExpectedMapped: false, Notes: "Non-ASCII field name"},
		{Field: parser.Field{Name: "空", Type: "string", Description: "Chinese Unicode field name", Mapping: ""}, System: SystemTypePACS, Category: "edge_case", ExpectedMapped: false},
	}
}

// GenerateAndSaveBenchmarkData generates 30 benchmark fields and saves to sample_data/
func GenerateAndSaveBenchmarkData(projectRoot string) error {
	// Generate 20 LIS + 10 PACS = 30 total
	lisFields := GenerateBenchmarkFields(20, SystemTypeLIS)
	pacsFields := GenerateBenchmarkFields(10, SystemTypePACS)
	allFields := append(lisFields, pacsFields...)

	sampleDataDir := filepath.Join(projectRoot, "sample_data")
	if err := os.MkdirAll(sampleDataDir, 0755); err != nil {
		return fmt.Errorf("failed to create sample_data dir: %w", err)
	}

	// Save combined benchmark
	combinedPath := filepath.Join(sampleDataDir, "benchmark_fields.yaml")
	if err := ExportBenchmarkFields(allFields, combinedPath); err != nil {
		return fmt.Errorf("failed to export benchmark fields: %w", err)
	}

	// Save LIS only
	lisPath := filepath.Join(sampleDataDir, "lis_benchmark.yaml")
	if err := ExportBenchmarkFields(lisFields, lisPath); err != nil {
		return fmt.Errorf("failed to export LIS benchmark: %w", err)
	}

	// Save PACS only
	pacsPath := filepath.Join(sampleDataDir, "pacs_benchmark.yaml")
	if err := ExportBenchmarkFields(pacsFields, pacsPath); err != nil {
		return fmt.Errorf("failed to export PACS benchmark: %w", err)
	}

	return nil
}
