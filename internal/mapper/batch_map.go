package mapper

import (
	"context"
	"sync"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// MapBatchResult contains the result of a batch mapping operation.
type MapBatchResult struct {
	SuccessCount int
	FailureCount int
	Duration     time.Duration
	Mappings     []FieldMapping
	Errors       []MappingError
}

// MapBatch maps a batch of fields concurrently using a worker pool.
// It implements partial failure handling: failures in one field do not affect others.
func MapBatch(fields []parser.Field) ([]FieldMapping, error) {
	if len(fields) == 0 {
		return nil, nil
	}

	const workerCount = 4
	fieldChan := make(chan parser.Field, len(fields))
	resultChan := make(chan fieldMappingResult, len(fields))
	errChan := make(chan error, 1)

	var wg sync.WaitGroup

	// Start worker pool
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for field := range fieldChan {
				mapping, err := MapField(field)
				resultChan <- fieldMappingResult{
					field:   field,
					mapping: mapping,
					err:     err,
				}
			}
		}()
	}

	// Producer: send fields to worker pool
	go func() {
		defer close(fieldChan)
		for i := range fields {
			fieldChan <- fields[i]
		}
	}()

	// Wait for workers and close result channel
	go func() {
		wg.Wait()
		close(resultChan)
		close(errChan)
	}()

	// Collect results
	var mappings []FieldMapping
	var errors []MappingError
	for result := range resultChan {
		if result.err != nil {
			errors = append(errors, MappingError{
				Field:   result.field.Name,
				Message: result.err.Error(),
			})
		} else {
			mappings = append(mappings, result.mapping)
		}
	}

	return mappings, nil
}

// fieldMappingResult holds the result of mapping a single field.
type fieldMappingResult struct {
	field   parser.Field
	mapping FieldMapping
	err     error
}

// MapBatchWithResult maps a batch of fields and returns detailed result.
func MapBatchWithResult(fields []parser.Field) (*MapBatchResult, error) {
	if len(fields) == 0 {
		return &MapBatchResult{
			SuccessCount: 0,
			FailureCount: 0,
			Duration:     0,
			Mappings:     []FieldMapping{},
			Errors:       []MappingError{},
		}, nil
	}

	start := time.Now()

	const workerCount = 4
	fieldChan := make(chan parser.Field, len(fields))
	resultChan := make(chan fieldMappingResult, len(fields))

	var wg sync.WaitGroup

	// Start worker pool
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for field := range fieldChan {
				mapping, err := MapField(field)
				resultChan <- fieldMappingResult{
					field:   field,
					mapping: mapping,
					err:     err,
				}
			}
		}()
	}

	// Producer: send fields to worker pool
	go func() {
		defer close(fieldChan)
		for i := range fields {
			fieldChan <- fields[i]
		}
	}()

	// Wait for workers and close result channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var mappings []FieldMapping
	var errors []MappingError
	for result := range resultChan {
		if result.err != nil {
			errors = append(errors, MappingError{
				Field:   result.field.Name,
				Message: result.err.Error(),
			})
		} else {
			mappings = append(mappings, result.mapping)
		}
	}

	duration := time.Since(start)

	return &MapBatchResult{
		SuccessCount: len(mappings),
		FailureCount: len(errors),
		Duration:     duration,
		Mappings:     mappings,
		Errors:       errors,
	}, nil
}

// MapBatchWithContext maps a batch of fields with context cancellation support.
func MapBatchWithContext(ctx context.Context, fields []parser.Field) ([]FieldMapping, error) {
	if len(fields) == 0 {
		return nil, nil
	}

	const workerCount = 4
	fieldChan := make(chan parser.Field, len(fields))
	resultChan := make(chan fieldMappingResult, len(fields))

	var wg sync.WaitGroup

	// Start worker pool
	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case field, ok := <-fieldChan:
					if !ok {
						return
					}
					mapping, err := MapField(field)
					resultChan <- fieldMappingResult{
						field:   field,
						mapping: mapping,
						err:     err,
					}
				}
			}
		}()
	}

	// Producer: send fields to worker pool
	go func() {
		defer close(fieldChan)
		for i := range fields {
			select {
			case <-ctx.Done():
				return
			case fieldChan <- fields[i]:
			}
		}
	}()

	// Wait for workers and close result channel
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var mappings []FieldMapping
	for result := range resultChan {
		if result.err == nil {
			mappings = append(mappings, result.mapping)
		}
	}

	return mappings, nil
}

// BenchmarkFields generates synthetic benchmark fields for performance testing.
func BenchmarkFields(count int, system string) []parser.Field {
	var fields []parser.Field
	fieldNames := []string{
		"patient_id", "patient_name", "gender", "birth_date", "phone", "address",
		"code", "value", "value_quantity", "unit", "status", "effective_time",
		"data_absent_reason", "interpretation",
		"lab_code", "lab_value", "lab_unit", "reference_range", "abnormal_flag",
		"report_code", "report_status", "report_date", "report_conclusion",
		"specimen_type", "collected_time", "container_id",
	}
	fieldTypes := []string{"string", "number", "date", "datetime"}

	for i := 0; i < count; i++ {
		idx := i % len(fieldNames)
		typeIdx := i % len(fieldTypes)
		fields = append(fields, parser.Field{
			Name:        fieldNames[idx],
			Type:        fieldTypes[typeIdx],
			Description: "Benchmark field for performance testing",
			Mapping:     "",
		})
	}

	return fields
}

// RunBenchmark runs a batch mapping benchmark with the given number of fields.
func RunBenchmark(fieldCount int) (*MapBatchResult, error) {
	fields := BenchmarkFields(fieldCount, "LIS")
	return MapBatchWithResult(fields)
}