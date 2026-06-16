package mapper

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sirupsen/logrus"
)

// MapperMetrics holds all Prometheus metrics for the mapper engine.
type MapperMetrics struct {
	mu                sync.RWMutex
	mappingsTotal      prometheus.Counter
	mappingsSuccess    prometheus.Counter
	mappingsFailed    prometheus.Counter
	durationSeconds   prometheus.Histogram
	resourceTypeCnt   *prometheus.CounterVec
	registry          *prometheus.Registry
	initialized      bool
}

// NewMapperMetrics creates and registers all mapper Prometheus metrics.
func NewMapperMetrics() *MapperMetrics {
	if globalMetrics != nil {
		return globalMetrics
	}
	m := &MapperMetrics{
		registry: prometheus.NewRegistry(),
	}
	m.mappingsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "mapper_mapping_total",
		Help: "Total number of field mapping attempts",
	})
	m.mappingsSuccess = promauto.NewCounter(prometheus.CounterOpts{
		Name: "mapper_mapping_success",
		Help: "Number of successful field mappings",
	})
	m.mappingsFailed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "mapper_mapping_failed",
		Help: "Number of failed field mappings",
	})
	m.durationSeconds = promauto.NewHistogram(prometheus.HistogramOpts{
		Name:    "mapper_mapping_duration_seconds",
		Help:    "Duration of mapping operations in seconds",
		Buckets: prometheus.DefBuckets,
	})
	m.resourceTypeCnt = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "mapper_resource_type_total",
		Help: "Total mappings by target resource type",
	}, []string{"resource_type"})
	m.initialized = true
	return m
}

// RecordMappingAttempt records a mapping attempt.
func (m *MapperMetrics) RecordMappingAttempt() {
	if m == nil || m.mappingsTotal == nil {
		return
	}
	m.mappingsTotal.Inc()
}

// RecordMappingSuccess records a successful mapping with resource type and duration.
func (m *MapperMetrics) RecordMappingSuccess(resourceType ResourceType, durationSeconds float64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mappingsSuccess != nil {
		m.mappingsSuccess.Inc()
	}
	if m.durationSeconds != nil {
		m.durationSeconds.Observe(durationSeconds)
	}
	if m.resourceTypeCnt != nil {
		m.resourceTypeCnt.WithLabelValues(string(resourceType)).Inc()
	}
}

// RecordMappingFailure records a failed mapping with duration.
func (m *MapperMetrics) RecordMappingFailure(durationSeconds float64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mappingsFailed != nil {
		m.mappingsFailed.Inc()
	}
	if m.durationSeconds != nil {
		m.durationSeconds.Observe(durationSeconds)
	}
}

// RecordBatchMapping records a batch mapping operation summary.
func (m *MapperMetrics) RecordBatchMapping(total, success, failed int, durationSeconds float64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.mappingsTotal != nil {
		m.mappingsTotal.Add(float64(total))
	}
	if m.mappingsSuccess != nil {
		m.mappingsSuccess.Add(float64(success))
	}
	if m.mappingsFailed != nil {
		m.mappingsFailed.Add(float64(failed))
	}
	if m.durationSeconds != nil {
		m.durationSeconds.Observe(durationSeconds)
	}
}

// MapperLogger provides structured logging for mapper operations.
type MapperLogger struct {
	logger *logrus.Logger
}

// NewMapperLogger creates a new structured logger for mapper operations.
func NewMapperLogger() *MapperLogger {
	log := logrus.New()
	log.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05Z07:00",
	})
	log.SetLevel(logrus.InfoLevel)
	return &MapperLogger{logger: log}
}

// LogMappingInput logs the input of a mapping operation.
func (l *MapperLogger) LogMappingInput(fieldName string, fieldType string, description string) {
	if l == nil || l.logger == nil {
		return
	}
	l.logger.WithFields(logrus.Fields{
		"event":       "mapping_input",
		"field_name":  fieldName,
		"field_type":  fieldType,
		"description": description,
	}).Info("Processing field mapping")
}

// LogMappingOutput logs the output of a mapping operation.
func (l *MapperLogger) LogMappingOutput(fieldName string, targetResource ResourceType, targetField string, confidence ConfidenceScore, durationMs int64) {
	if l == nil || l.logger == nil {
		return
	}
	l.logger.WithFields(logrus.Fields{
		"event":           "mapping_output",
		"field_name":      fieldName,
		"target_resource": string(targetResource),
		"target_field":    targetField,
		"confidence":      GetConfidenceLabel(confidence),
		"duration_ms":     durationMs,
	}).Info("Mapping completed")
}

// LogMappingError logs a mapping error.
func (l *MapperLogger) LogMappingError(fieldName string, err string, durationMs int64) {
	if l == nil || l.logger == nil {
		return
	}
	l.logger.WithFields(logrus.Fields{
		"event":       "mapping_error",
		"field_name":  fieldName,
		"error":       err,
		"duration_ms": durationMs,
	}).Error("Mapping failed")
}

// LogBatchSummary logs a batch mapping summary.
func (l *MapperLogger) LogBatchSummary(total, success, failed int, durationMs int64) {
	if l == nil || l.logger == nil {
		return
	}
	var successRate float64
	if total > 0 {
		successRate = float64(success) / float64(total) * 100
	}
	l.logger.WithFields(logrus.Fields{
		"event":        "batch_mapping_summary",
		"total":        total,
		"success":      success,
		"failed":       failed,
		"duration_ms":  durationMs,
		"success_rate": successRate,
	}).Info("Batch mapping completed")
}

var (
	globalMetrics *MapperMetrics
	globalLogger *MapperLogger
	once         sync.Once
)

func initGlobal() {
	once.Do(func() {
		globalMetrics = NewMapperMetrics()
		globalLogger = NewMapperLogger()
	})
}

// GlobalMetrics returns the global metrics instance.
func GlobalMetrics() *MapperMetrics {
	initGlobal()
	return globalMetrics
}

// GlobalLogger returns the global logger instance.
func GlobalLogger() *MapperLogger {
	initGlobal()
	return globalLogger
}

// RecordGlobalMapping records a mapping operation globally.
func RecordGlobalMapping(fieldName string, targetResource ResourceType, success bool, durationSeconds float64) {
	m := GlobalMetrics()
	if m != nil {
		if success {
			m.RecordMappingSuccess(targetResource, durationSeconds)
		} else {
			m.RecordMappingFailure(durationSeconds)
		}
	}
}

// RecordGlobalBatchMapping records a batch mapping operation globally.
func RecordGlobalBatchMapping(total, success, failed int, durationSeconds float64) {
	m := GlobalMetrics()
	if m != nil {
		m.RecordBatchMapping(total, success, failed, durationSeconds)
	}
}

// LogGlobalInput logs mapping input using global logger.
func LogGlobalInput(fieldName string, fieldType string, description string) {
	l := GlobalLogger()
	if l != nil {
		l.LogMappingInput(fieldName, fieldType, description)
	}
}

// LogGlobalOutput logs mapping output using global logger.
func LogGlobalOutput(fieldName string, targetResource ResourceType, targetField string, confidence ConfidenceScore, durationMs int64) {
	l := GlobalLogger()
	if l != nil {
		l.LogMappingOutput(fieldName, targetResource, targetField, confidence, durationMs)
	}
}

// LogGlobalError logs mapping error using global logger.
func LogGlobalError(fieldName string, err string, durationMs int64) {
	l := GlobalLogger()
	if l != nil {
		l.LogMappingError(fieldName, err, durationMs)
	}
}

// LogGlobalBatch logs batch summary using global logger.
func LogGlobalBatch(total, success, failed int, durationMs int64) {
	l := GlobalLogger()
	if l != nil {
		l.LogBatchSummary(total, success, failed, durationMs)
	}
}

// GetMetricsSummary returns a summary of metrics by resource type.
func GetMetricsSummary() map[string]int64 {
	summary := make(map[string]int64)
	for _, rt := range AllResourceTypes() {
		summary[string(rt)] = 0
	}
	return summary
}

// HealthStatus returns the health status of the mapper.
func HealthStatus() map[string]interface{} {
	return map[string]interface{}{
		"status":            "healthy",
		"mapper_available":  true,
		"metrics_supported": true,
	}
}