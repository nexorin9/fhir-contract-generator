package mapper

import (
	"testing"
	"time"
)

func TestNewMapperMetrics(t *testing.T) {
	m := GlobalMetrics()
	if m == nil {
		t.Fatal("GlobalMetrics returned nil")
	}
}

func TestRecordMappingSuccess(t *testing.T) {
	m := GlobalMetrics()
	duration := 10 * time.Millisecond
	m.RecordMappingSuccess(ResourceTypeObservation, duration.Seconds())
}

func TestRecordMappingFailure(t *testing.T) {
	m := GlobalMetrics()
	duration := 5 * time.Millisecond
	m.RecordMappingFailure(duration.Seconds())
}

func TestRecordBatchMapping(t *testing.T) {
	m := GlobalMetrics()
	duration := 100 * time.Millisecond
	m.RecordBatchMapping(20, 18, 2, duration.Seconds())
}

func TestNewMapperLogger(t *testing.T) {
	l := GlobalLogger()
	if l == nil {
		t.Fatal("GlobalLogger returned nil")
	}
	if l.logger == nil {
		t.Error("logger is nil")
	}
}

func TestLogMappingInput(t *testing.T) {
	l := GlobalLogger()
	l.LogMappingInput("test_field", "string", "test description")
}

func TestLogMappingOutput(t *testing.T) {
	l := GlobalLogger()
	l.LogMappingOutput("test_field", ResourceTypeObservation, "value", ConfidenceHigh, 10)
}

func TestLogMappingError(t *testing.T) {
	l := GlobalLogger()
	l.LogMappingError("test_field", "test error", 5)
}

func TestLogBatchSummary(t *testing.T) {
	l := GlobalLogger()
	l.LogBatchSummary(20, 18, 2, 100)
}

func TestHealthStatus(t *testing.T) {
	status := HealthStatus()
	if status == nil {
		t.Fatal("HealthStatus returned nil")
	}
	if status["status"] != "healthy" {
		t.Errorf("expected status 'healthy', got '%v'", status["status"])
	}
	if status["mapper_available"] != true {
		t.Error("expected mapper_available to be true")
	}
}

func TestGetMetricsSummary(t *testing.T) {
	summary := GetMetricsSummary()
	if summary == nil {
		t.Fatal("GetMetricsSummary returned nil")
	}
	expectedTypes := []ResourceType{
		ResourceTypePatient,
		ResourceTypeObservation,
		ResourceTypeLabResult,
		ResourceTypeDiagnosticReport,
		ResourceTypeSpecimen,
		ResourceTypeOrganization,
		ResourceTypePractitioner,
		ResourceTypeDevice,
	}
	for _, rt := range expectedTypes {
		if _, ok := summary[string(rt)]; !ok {
			t.Errorf("expected resource type %s in summary", rt)
		}
	}
}

func TestRecordGlobalMapping(t *testing.T) {
	RecordGlobalMapping("test_field", ResourceTypeObservation, true, 0.01)
	RecordGlobalMapping("test_field2", ResourceTypePatient, false, 0.005)
}

func TestRecordGlobalBatch(t *testing.T) {
	RecordGlobalBatchMapping(20, 18, 2, 0.1)
}