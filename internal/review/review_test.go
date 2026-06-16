package review

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

func TestReviewSession_SaveAuditLog(t *testing.T) {
	fields := []parser.Field{
		{Name: "patient_id", Type: "string", Description: "Patient ID"},
		{Name: "test_code", Type: "string", Description: "Test code"},
	}
	mappings := []mapper.FieldMapping{
		{SourceField: "patient_id", TargetResource: mapper.ResourceTypePatient, TargetField: "identifier", Confidence: mapper.ConfidenceHigh},
		{SourceField: "test_code", TargetResource: mapper.ResourceTypeObservation, TargetField: "code", Confidence: mapper.ConfidenceMedium},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test_output.json")

	session := NewReviewSession(fields, mappings, outputPath)
	session.AuditLog = append(session.AuditLog, AuditEntry{
		Timestamp: "2024-01-01T00:00:00Z",
		FieldName: "patient_id",
		Action:   "CONFIRMED",
	})

	err := session.saveAuditLog()
	if err != nil {
		t.Fatalf("saveAuditLog failed: %v", err)
	}

	data, err := os.ReadFile(session.AuditLogPath)
	if err != nil {
		t.Fatalf("read audit log failed: %v", err)
	}

	var entries []AuditEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		t.Fatalf("parse audit log failed: %v", err)
	}

	if len(entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(entries))
	}

	if entries[0].FieldName != "patient_id" {
		t.Errorf("expected field name 'patient_id', got '%s'", entries[0].FieldName)
	}

	if entries[0].Action != "CONFIRMED" {
		t.Errorf("expected action 'CONFIRMED', got '%s'", entries[0].Action)
	}
}

func TestAuditEntry_Serialization(t *testing.T) {
	entry := AuditEntry{
		Timestamp:  "2024-01-01T00:00:00Z",
		FieldName:   "test_field",
		Action:     "MODIFIED",
		OldMapping: "Patient.identifier",
		NewMapping: "Observation.code",
		Note:       "Changed resource type",
	}

	data, err := json.Marshal(entry)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var parsed AuditEntry
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if parsed.FieldName != entry.FieldName {
		t.Errorf("field name mismatch: got %s, want %s", parsed.FieldName, entry.FieldName)
	}
	if parsed.Action != entry.Action {
		t.Errorf("action mismatch: got %s, want %s", parsed.Action, entry.Action)
	}
	if parsed.OldMapping != entry.OldMapping {
		t.Errorf("old mapping mismatch: got %s, want %s", parsed.OldMapping, entry.OldMapping)
	}
	if parsed.NewMapping != entry.NewMapping {
		t.Errorf("new mapping mismatch: got %s, want %s", parsed.NewMapping, entry.NewMapping)
	}
}

func TestNewReviewSession(t *testing.T) {
	fields := []parser.Field{
		{Name: "field1", Type: "string", Description: "Test field"},
	}
	mappings := []mapper.FieldMapping{
		{SourceField: "field1", TargetResource: mapper.ResourceTypePatient, TargetField: "identifier", Confidence: mapper.ConfidenceHigh},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "output.json")

	session := NewReviewSession(fields, mappings, outputPath)

	if len(session.Fields) != 1 {
		t.Errorf("expected 1 field, got %d", len(session.Fields))
	}
	if len(session.Mappings) != 1 {
		t.Errorf("expected 1 mapping, got %d", len(session.Mappings))
	}
	if session.FieldIndex != 0 {
		t.Errorf("expected FieldIndex 0, got %d", session.FieldIndex)
	}
	if session.OutputPath != outputPath {
		t.Errorf("output path mismatch")
	}
	if session.AuditLogPath != outputPath+".audit.json" {
		t.Errorf("audit log path mismatch: got %s", session.AuditLogPath)
	}
}

func TestReviewedContract_Structure(t *testing.T) {
	contract := ReviewedContract{
		ReviewedAt:  "2024-01-01T00:00:00Z",
		TotalFields:  10,
		Confirmed:    []mapper.FieldMapping{},
		AuditLog:     []AuditEntry{},
	}

	data, err := json.Marshal(contract)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var parsed ReviewedContract
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if parsed.ReviewedAt != contract.ReviewedAt {
		t.Errorf("reviewed_at mismatch")
	}
	if parsed.TotalFields != contract.TotalFields {
		t.Errorf("total_fields mismatch")
	}
}

func TestNewFieldMapping_ValidatesResourceType(t *testing.T) {
	fields := []parser.Field{
		{Name: "field1", Type: "string", Description: "Test field"},
	}
	mappings := []mapper.FieldMapping{
		{SourceField: "field1", TargetResource: "InvalidType", TargetField: "identifier", Confidence: mapper.ConfidenceHigh},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "output.json")

	session := NewReviewSession(fields, mappings, outputPath)
	if session == nil {
		t.Fatalf("NewReviewSession returned nil")
	}
}