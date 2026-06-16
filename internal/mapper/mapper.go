package mapper

import (
	"fmt"
	"time"
)

// ResourceType represents a FHIR R4 resource type
type ResourceType string

const (
	ResourceTypePatient           ResourceType = "Patient"
	ResourceTypeObservation       ResourceType = "Observation"
	ResourceTypeLabResult         ResourceType = "LabResult"
	ResourceTypeDiagnosticReport  ResourceType = "DiagnosticReport"
	ResourceTypeSpecimen          ResourceType = "Specimen"
	ResourceTypeOrganization     ResourceType = "Organization"
	ResourceTypePractitioner      ResourceType = "Practitioner"
	ResourceTypeDevice            ResourceType = "Device"
)

// AllResourceTypes returns all supported FHIR resource types
func AllResourceTypes() []ResourceType {
	return []ResourceType{
		ResourceTypePatient,
		ResourceTypeObservation,
		ResourceTypeLabResult,
		ResourceTypeDiagnosticReport,
		ResourceTypeSpecimen,
		ResourceTypeOrganization,
		ResourceTypePractitioner,
		ResourceTypeDevice,
	}
}

// IsValid checks if the resource type is valid
func (rt ResourceType) IsValid() bool {
	for _, t := range AllResourceTypes() {
		if rt == t {
			return true
		}
	}
	return false
}

// String returns the string representation of ResourceType
func (rt ResourceType) String() string {
	return string(rt)
}

// FieldMapping represents a mapping from a source field to a FHIR target field
type FieldMapping struct {
	SourceField    string
	TargetResource ResourceType
	TargetField    string
	Confidence     ConfidenceScore
	ValidationRule string
}

// NewFieldMapping creates a new FieldMapping
func NewFieldMapping(sourceField string, targetResource ResourceType, targetField string, confidence ConfidenceScore, validationRule string) (FieldMapping, error) {
	if sourceField == "" {
		return FieldMapping{}, fmt.Errorf("source field cannot be empty")
	}
	if !targetResource.IsValid() {
		return FieldMapping{}, fmt.Errorf("invalid target resource type: %s", targetResource)
	}
	if targetField == "" {
		return FieldMapping{}, fmt.Errorf("target field cannot be empty")
	}
	return FieldMapping{
		SourceField:    sourceField,
		TargetResource: targetResource,
		TargetField:    targetField,
		Confidence:     confidence,
		ValidationRule: validationRule,
	}, nil
}

// MappingResult contains the result of a mapping operation
type MappingResult struct {
	Mappings  []FieldMapping
	Unmapped  []FieldMapping
	Errors    []MappingError
	Duration  time.Duration
}

// MappingError represents an error during mapping
type MappingError struct {
	Field   string
	Message string
}

// UnmappedReport contains the report of unmapped fields
type UnmappedReport struct {
	Fields      []FieldMapping
	ByReason    map[UnmappedReason][]FieldMapping
	Summary     string
	TotalCount  int
}

// UnmappedReason represents the reason a field was not mapped
type UnmappedReason string

const (
	UnmappedReasonUnknownField   UnmappedReason = "UNKNOWN_FIELD"
	UnmappedReasonTypeMismatch   UnmappedReason = "TYPE_MISMATCH"
	UnmappedReasonRequiresHuman  UnmappedReason = "REQUIRES_HUMAN"
	UnmappedReasonExplicitIgnore UnmappedReason = "EXPLICIT_IGNORE"
)

// GetResourceTypes returns all supported resource types
func GetResourceTypes() []ResourceType {
	return AllResourceTypes()
}