package llm

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/config"
)

func cfgWithKey() *config.Config {
	return &config.Config{LLM: config.LLMConfig{APIKey: "sk-test"}}
}

func cfgWithoutKey() *config.Config {
	return &config.Config{LLM: config.LLMConfig{APIKey: ""}}
}

func TestNewLLMAssister(t *testing.T) {
	cfg := cfgWithoutKey()
	la, err := NewLLMAssister(cfg)
	if err != nil {
		t.Fatalf("NewLLMAssister failed: %v", err)
	}
	if la == nil {
		t.Fatal("expected non-nil LLMAssister")
	}
}

func TestIsAvailable_NoAPIKey(t *testing.T) {
	cfg := cfgWithoutKey()
	la, _ := NewLLMAssister(cfg)
	if la.isAvailable() {
		t.Fatal("should not be available without API key")
	}
}

func TestIsAvailable_ScriptNotFound(t *testing.T) {
	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = "./nonexistent/scripts/llm_assist.py"
	if la.isAvailable() {
		t.Fatal("should not be available when script does not exist")
	}
}

func TestPythonPath(t *testing.T) {
	cfg := cfgWithoutKey()
	la, _ := NewLLMAssister(cfg)
	path := la.pythonPath()
	if path == "" {
		t.Fatal("pythonPath should return a non-empty string")
	}
}

func TestAssistMapping_NotAvailable(t *testing.T) {
	cfg := cfgWithoutKey()
	la, _ := NewLLMAssister(cfg)
	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)
	if suggestions != nil {
		t.Fatal("AssistMapping should return nil suggestions when not available")
	}
	if err == nil {
		t.Fatal("AssistMapping should return an error when not available (explicit error on missing API key)")
	}
}

func TestAssistMapping_PythonNotFound(t *testing.T) {
	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = "./nonexistent/scripts/llm_assist.py"
	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)
	if suggestions != nil {
		t.Fatal("AssistMapping should return nil suggestions when script not found")
	}
	if err == nil {
		t.Fatal("AssistMapping should return an error when script not found")
	}
}

func TestAssistMapping_TimeoutDegradation(t *testing.T) {
	tmpScript := "/tmp/test_timeout.py"
	content := `import sys,json,time;time.sleep(10);print(json.dumps({"suggestions":[],"error":"timeout"}))`
	if err := os.WriteFile(tmpScript, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}
	defer os.Remove(tmpScript)

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = tmpScript
	la.timeout = 100

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("expected ErrTimeout, got: %v", err)
	}
	if suggestions != nil {
		t.Fatal("suggestions should be nil on timeout")
	}
}

func TestBytesReader_Read(t *testing.T) {
	br := &bytesReader{data: []byte("hello")}
	p := make([]byte, 10)
	n, err := br.Read(p)
	if n != 5 || err != nil {
		t.Fatalf("Read returned n=%d, err=%v", n, err)
	}
	if string(p[:n]) != "hello" {
		t.Fatalf("expected 'hello', got '%s'", string(p[:n]))
	}

	_, err2 := br.Read(p)
	if err2 != io.EOF {
		t.Fatalf("expected EOF on second read, got: %v", err2)
	}
}

func TestLLMField_JSON(t *testing.T) {
	field := LLMField{Name: "patient_id", Type: "string", Description: "Patient identifier"}
	b, err := json.Marshal(field)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var parsed LLMField
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if parsed.Name != field.Name || parsed.Type != field.Type {
		t.Fatal("field JSON round-trip failed")
	}
}

func TestLLMSuggestion_JSON(t *testing.T) {
	suggestion := LLMSuggestion{
		SourceField:    "patient_id",
		TargetResource: "Patient",
		TargetField:    "Patient.identifier[0].value",
		Confidence:    0.85,
		Reason:        "pattern match",
	}
	b, err := json.Marshal(suggestion)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	var parsed LLMSuggestion
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	if parsed.SourceField != suggestion.SourceField || parsed.Confidence != suggestion.Confidence {
		t.Fatal("suggestion JSON round-trip failed")
	}
}

func TestAssistMapping_EmptyFields(t *testing.T) {
	cfg := cfgWithoutKey()
	la, _ := NewLLMAssister(cfg)
	fields := []LLMField{}
	suggestions, err := la.AssistMapping(fields)
	if suggestions != nil {
		t.Fatal("expected nil suggestions for empty fields")
	}
	if err == nil {
		t.Fatal("AssistMapping should return an error when API key is missing, even with empty fields")
	}
}
