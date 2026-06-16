package parser

import (
	"testing"
)

func TestParseYAML_NormalFormat(t *testing.T) {
	yamlData := []byte(`
fields:
  - name: patient_id
    type: string
    description: 患者唯一标识
    mapping: Patient.id
  - name: lab_code
    type: string
    description: 检验项目代码
    mapping: Observation.code
  - name: result_value
    type: string
    description: 检验结果值
    mapping: Observation.value
`)
	fields, err := ParseYAML(yamlData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 3 {
		t.Fatalf("expected 3 fields, got %d", len(fields))
	}
	if fields[0].Name != "patient_id" || fields[0].Mapping != "Patient.id" {
		t.Errorf("first field mismatch: got %+v", fields[0])
	}
}

func TestParseJSON_NormalFormat(t *testing.T) {
	jsonData := []byte(`{
  "fields": [
    {
      "name": "patient_id",
      "type": "string",
      "description": "患者唯一标识",
      "mapping": "Patient.id"
    },
    {
      "name": "lab_code",
      "type": "string",
      "description": "检验项目代码",
      "mapping": "Observation.code"
    }
  ]
}`)
	fields, err := ParseJSON(jsonData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(fields))
	}
	if fields[1].Name != "lab_code" || fields[1].Mapping != "Observation.code" {
		t.Errorf("second field mismatch: got %+v", fields[1])
	}
}

func TestParseYAML_EmptyFile(t *testing.T) {
	fields, err := ParseYAML([]byte(""))
	if fields != nil {
		t.Errorf("expected nil fields for empty file, got %v", fields)
	}
	if !err.HasErrors() {
		t.Error("expected errors for empty file")
	}
}

func TestParseJSON_EmptyFile(t *testing.T) {
	fields, err := ParseJSON([]byte(""))
	if fields != nil {
		t.Errorf("expected nil fields for empty file, got %v", fields)
	}
	if !err.HasErrors() {
		t.Error("expected errors for empty file")
	}
}

func TestParseYAML_IllegalFormat(t *testing.T) {
	illegalYAML := []byte(`
fields:
  - name: [invalid
    type: string
`)
	fields, err := ParseYAML(illegalYAML)
	if fields != nil {
		t.Errorf("expected nil fields for illegal format, got %v", fields)
	}
	if !err.HasErrors() {
		t.Error("expected errors for illegal YAML format")
	}
}

func TestParseJSON_IllegalFormat(t *testing.T) {
	illegalJSON := []byte(`{"fields": [{ "name": "test" ]}`)
	fields, err := ParseJSON(illegalJSON)
	if fields != nil {
		t.Errorf("expected nil fields for illegal format, got %v", fields)
	}
	if !err.HasErrors() {
		t.Error("expected errors for illegal JSON format")
	}
}

func TestParseYAML_MissingDescription(t *testing.T) {
	yamlData := []byte(`
fields:
  - name: patient_id
    type: string
`)
	fields, err := ParseYAML(yamlData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(fields))
	}
	if fields[0].Description != "" {
		t.Errorf("expected empty description, got %q", fields[0].Description)
	}
}

func TestParseYAML_MissingName(t *testing.T) {
	yamlData := []byte(`
fields:
  - type: string
    description: test
`)
	fields, err := ParseYAML(yamlData)
	if !err.HasErrors() {
		t.Error("expected errors for missing field name")
	}
	if fields != nil && len(fields) > 0 {
		t.Errorf("expected no fields for missing name, got %d", len(fields))
	}
}

func TestParseYAML_NestedWrapper(t *testing.T) {
	yamlData := []byte(`
interface:
  fields:
    - name: patient_id
      type: string
      mapping: Patient.id
`)
	fields, err := ParseYAML(yamlData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(fields))
	}
}

func TestParseYAML_DataWrapper(t *testing.T) {
	yamlData := []byte(`
data:
  fields:
    - name: lab_code
      type: string
      mapping: Observation.code
`)
	fields, err := ParseYAML(yamlData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(fields))
	}
}

func TestParseJSON_WhitespaceFields(t *testing.T) {
	jsonData := []byte(`{
  "fields": [
    {
      "name": "  patient_id  ",
      "type": "  string  ",
      "description": "  患者标识  ",
      "mapping": "  Patient.id  "
    }
  ]
}`)
	fields, err := ParseJSON(jsonData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(fields))
	}
	if fields[0].Name != "patient_id" || fields[0].Mapping != "Patient.id" {
		t.Errorf("field values not trimmed: got name=%q, mapping=%q", fields[0].Name, fields[0].Mapping)
	}
}

func TestParseYAML_MultipleFieldsWithMissingMapping(t *testing.T) {
	yamlData := []byte(`
fields:
  - name: field_a
    type: string
  - name: field_b
    type: integer
    mapping: Observation.status
  - name: field_c
    type: string
    description: 无 mapping 的字段
`)
	fields, err := ParseYAML(yamlData)
	if err.HasErrors() {
		t.Fatalf("unexpected errors: %v", err)
	}
	if len(fields) != 3 {
		t.Fatalf("expected 3 fields, got %d", len(fields))
	}
	if fields[0].Mapping != "" {
		t.Errorf("expected empty mapping for field_a, got %q", fields[0].Mapping)
	}
	if fields[1].Mapping != "Observation.status" {
		t.Errorf("expected mapping for field_b, got %q", fields[1].Mapping)
	}
}