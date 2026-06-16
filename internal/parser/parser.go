package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Field represents a parsed interface field.
type Field struct {
	Name        string `json:"name" yaml:"name"`
	Type        string `json:"type" yaml:"type"`
	Description string `json:"description" yaml:"description"`
	Mapping     string `json:"mapping" yaml:"mapping"`
}

// ParseErrors holds structured parse errors.
type ParseErrors struct {
	Errors []ParseError
}

// ParseError represents a single parse error with context.
type ParseError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
	Line    int    `json:"line,omitempty"`
}

// Error implements the error interface.
func (p *ParseErrors) Error() string {
	if p == nil || len(p.Errors) == 0 {
		return ""
	}
	var msgs []string
	for _, e := range p.Errors {
		if e.Field != "" {
			msgs = append(msgs, fmt.Sprintf("[%s] %s", e.Field, e.Message))
		} else {
			msgs = append(msgs, e.Message)
		}
	}
	return strings.Join(msgs, "; ")
}

// HasErrors returns true if there are any errors.
func (p *ParseErrors) HasErrors() bool {
	return p != nil && len(p.Errors) > 0
}

// AddError adds a new error to the collection.
func (p *ParseErrors) AddError(msg string) {
	p.Errors = append(p.Errors, ParseError{Message: msg})
}

// AddFieldError adds a field-specific error.
func (p *ParseErrors) AddFieldError(field, msg string) {
	p.Errors = append(p.Errors, ParseError{Field: field, Message: msg})
}

// ParseYAML parses a YAML interface document and returns structured fields.
func ParseYAML(data []byte) ([]Field, *ParseErrors) {
	parseErrs := &ParseErrors{}

	if len(data) == 0 {
		parseErrs.AddError("empty YAML file")
		return nil, parseErrs
	}

	var raw map[string]interface{}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		parseErrs.AddError(fmt.Sprintf("invalid YAML format: %v", err))
		return nil, parseErrs
	}

	return extractDocument(raw, parseErrs)
}

// ParseJSON parses a JSON interface document and returns structured fields.
func ParseJSON(data []byte) ([]Field, *ParseErrors) {
	parseErrs := &ParseErrors{}

	if len(data) == 0 {
		parseErrs.AddError("empty JSON file")
		return nil, parseErrs
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		parseErrs.AddError(fmt.Sprintf("invalid JSON format: %v", err))
		return nil, parseErrs
	}

	return extractDocument(raw, parseErrs)
}

// ParseYAMLFile parses a YAML file from the given path.
func ParseYAMLFile(path string) ([]Field, *ParseErrors) {
	data, err := os.ReadFile(path)
	if err != nil {
		parseErrs := &ParseErrors{}
		parseErrs.AddError(fmt.Sprintf("failed to read file: %v", err))
		return nil, parseErrs
	}
	return ParseYAML(data)
}

// ParseJSONFile parses a JSON file from the given path.
func ParseJSONFile(path string) ([]Field, *ParseErrors) {
	data, err := os.ReadFile(path)
	if err != nil {
		parseErrs := &ParseErrors{}
		parseErrs.AddError(fmt.Sprintf("failed to read file: %v", err))
		return nil, parseErrs
	}
	return ParseJSON(data)
}

// extractDocument is the top-level extraction entry point.
func extractDocument(raw map[string]interface{}, parseErrs *ParseErrors) ([]Field, *ParseErrors) {
	// Strategy 1: look for common wrapper keys
	for _, key := range []string{"fields", "interface", "interfaces", "data"} {
		if v, ok := raw[key]; ok {
			if fields := tryExtract(v, parseErrs); fields != nil {
				return fields, parseErrs
			}
		}
	}

	// Strategy 2: direct field-list style [{name:..., type:...}, ...]
	if fields := tryExtract(raw, parseErrs); fields != nil {
		return fields, parseErrs
	}

	parseErrs.AddError("no recognizable fields structure found in document")
	return nil, parseErrs
}

// tryExtract attempts to extract fields from a value.
// Returns nil if the value cannot be interpreted as a field list.
func tryExtract(v interface{}, parseErrs *ParseErrors) []Field {
	switch val := v.(type) {
	case []interface{}:
		return extractFieldList(val, parseErrs)
	case map[string]interface{}:
		// Could be a direct field map: { "field_name": { type:..., description:... } }
		return extractDirectFieldMap(val, parseErrs)
	}
	return nil
}

// extractFieldList extracts fields from a list of field objects.
func extractFieldList(list []interface{}, parseErrs *ParseErrors) []Field {
	fields := make([]Field, 0, len(list))
	for i, item := range list {
		m, ok := item.(map[string]interface{})
		if !ok {
			parseErrs.AddFieldError(fmt.Sprintf("[index %d]", i), "expected object for field")
			continue
		}
		field := parseFieldFromMap(m, parseErrs)
		if field != nil && field.Name != "" {
			fields = append(fields, *field)
		}
	}
	return fields
}

// extractDirectFieldMap handles maps where keys are field names and values
// are metadata objects, e.g., { "patient_id": { "type": "string", ... } }
func extractDirectFieldMap(m map[string]interface{}, parseErrs *ParseErrors) []Field {
	if len(m) == 0 {
		return nil
	}
	// Verify it looks like a field-name → metadata map (not a field descriptor itself)
	hasStringKeys := false
	hasFieldMetadata := false
	for k, v := range m {
		if _, ok := v.(string); ok {
			// Could be a flat field descriptor: { "name": "patient_id", "type": "string" }
			if k == "name" || k == "type" || k == "description" || k == "mapping" {
				hasFieldMetadata = true
			}
		}
		if _, ok := v.(map[string]interface{}); ok {
			// Likely a direct field map
			hasStringKeys = true
		}
	}
	if hasFieldMetadata && !hasStringKeys {
		// Looks like a direct field descriptor, not a field-name → metadata map
		return nil
	}
	if !hasStringKeys {
		return nil
	}

	fields := make([]Field, 0, len(m))
	for name, meta := range m {
		metaMap, ok := meta.(map[string]interface{})
		if !ok {
			continue
		}
		field := Field{Name: strings.TrimSpace(name)}
		if t, ok := metaMap["type"].(string); ok {
			field.Type = strings.TrimSpace(t)
		}
		if desc, ok := metaMap["description"].(string); ok {
			field.Description = strings.TrimSpace(desc)
		}
		if mapping, ok := metaMap["mapping"].(string); ok {
			field.Mapping = strings.TrimSpace(mapping)
		}
		fields = append(fields, field)
	}
	return fields
}

// parseFieldFromMap converts a map to a Field, or returns nil if name is missing.
func parseFieldFromMap(m map[string]interface{}, parseErrs *ParseErrors) *Field {
	field := &Field{}

	if name, ok := m["name"].(string); ok {
		field.Name = strings.TrimSpace(name)
	}
	if field.Name == "" {
		if parseErrs != nil {
			parseErrs.AddFieldError("<unknown>", "field name is required")
		}
		return nil
	}

	if t, ok := m["type"].(string); ok {
		field.Type = strings.TrimSpace(t)
	}
	if desc, ok := m["description"].(string); ok {
		field.Description = strings.TrimSpace(desc)
	}
	if mapping, ok := m["mapping"].(string); ok {
		field.Mapping = strings.TrimSpace(mapping)
	}

	return field
}