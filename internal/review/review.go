package review

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
	"github.com/chaosforge/fhir-contract-generator/internal/parser"
)

// AuditEntry represents a single audit log entry.
type AuditEntry struct {
	Timestamp   string `json:"timestamp"`
	FieldName   string `json:"field_name"`
	Action      string `json:"action"` // CONFIRMED, MODIFIED, REJECTED, SKIPPED
	OldMapping  string `json:"old_mapping,omitempty"`
	NewMapping  string `json:"new_mapping,omitempty"`
	Note        string `json:"note,omitempty"`
}

// ReviewSession holds the state of an interactive review session.
type ReviewSession struct {
	Fields         []parser.Field
	Mappings       []mapper.FieldMapping
	AuditLog       []AuditEntry
	FieldIndex     int
	OutputPath     string
	AuditLogPath   string
}

// NewReviewSession creates a new review session.
func NewReviewSession(fields []parser.Field, mappings []mapper.FieldMapping, outputPath string) *ReviewSession {
	return &ReviewSession{
		Fields:       fields,
		Mappings:     mappings,
		AuditLog:     []AuditEntry{},
		FieldIndex:   0,
		OutputPath:   outputPath,
		AuditLogPath: outputPath + ".audit.json",
	}
}

// Run starts the interactive review session.
func (rs *ReviewSession) Run() error {
	fmt.Println("\n=== FHIR 契约交互式审核模式 ===")
	fmt.Printf("共 %d 个字段待审核\n\n", len(rs.Mappings))
	fmt.Println("操作说明:")
	fmt.Println("  y - 确认当前映射")
	fmt.Println("  n - 拒绝当前映射（标记为需人工审核）")
	fmt.Println("  r - 修改映射（重新输入目标资源/字段）")
	fmt.Println("  s - 跳过当前字段")
	fmt.Println("  q - 退出审核（已审核字段会被保存）")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)
	fieldMappings := make(map[string]mapper.FieldMapping)

	for rs.FieldIndex < len(rs.Mappings) {
		mapping := rs.Mappings[rs.FieldIndex]
		field := rs.Fields[rs.FieldIndex]

		fmt.Printf("--- [%d/%d] 字段: %s ---\n", rs.FieldIndex+1, len(rs.Mappings), field.Name)
		fmt.Printf("  类型: %s | 描述: %s\n", field.Type, field.Description)
		fmt.Printf("  当前映射: %s.%s (置信度: %s)\n",
			mapping.TargetResource, mapping.TargetField, mapper.GetConfidenceLabel(mapping.Confidence))

		if reasons := mapper.GetConfidenceReasons(mapping.Confidence); len(reasons) > 0 {
			fmt.Printf("  置信度理由: %s\n", strings.Join(reasons, "; "))
		}

		fmt.Print("\n请输入操作 (y/n/r/s/q): ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("读取输入失败: %v", err)
		}
		input = strings.TrimSpace(strings.ToLower(input))

		switch input {
		case "y":
			// Confirm
			fieldMappings[field.Name] = mapping
			rs.AuditLog = append(rs.AuditLog, AuditEntry{
				Timestamp:  time.Now().Format(time.RFC3339),
				FieldName:   field.Name,
				Action:     "CONFIRMED",
				OldMapping: fmt.Sprintf("%s.%s", mapping.TargetResource, mapping.TargetField),
			})
			fmt.Print("  ✓ 已确认\n\n")
			rs.FieldIndex++

		case "n":
			// Reject
			rs.AuditLog = append(rs.AuditLog, AuditEntry{
				Timestamp:  time.Now().Format(time.RFC3339),
				FieldName:   field.Name,
				Action:     "REJECTED",
				OldMapping: fmt.Sprintf("%s.%s", mapping.TargetResource, mapping.TargetField),
				Note:       "Requires manual mapping",
			})
			fmt.Print("  ✗ 已拒绝，需人工审核\n\n")
			rs.FieldIndex++

		case "r":
			// Modify
			newMapping, err := rs.promptNewMapping(reader, field, mapping)
			if err != nil {
				fmt.Printf("  修改失败: %v\n\n", err)
				continue
			}
			fieldMappings[field.Name] = newMapping
			rs.AuditLog = append(rs.AuditLog, AuditEntry{
				Timestamp:  time.Now().Format(time.RFC3339),
				FieldName:   field.Name,
				Action:     "MODIFIED",
				OldMapping: fmt.Sprintf("%s.%s", mapping.TargetResource, mapping.TargetField),
				NewMapping: fmt.Sprintf("%s.%s", newMapping.TargetResource, newMapping.TargetField),
			})
			fmt.Print("  ✓ 映射已修改\n\n")
			rs.FieldIndex++

		case "s":
			// Skip
			rs.AuditLog = append(rs.AuditLog, AuditEntry{
				Timestamp: time.Now().Format(time.RFC3339),
				FieldName: field.Name,
				Action:    "SKIPPED",
			})
			fmt.Print("  → 已跳过\n\n")
			rs.FieldIndex++

		case "q":
			fmt.Print("\n退出审核，保存已审核结果...\n")
			// Save what we have so far
			return rs.savePartial(fieldMappings)

		default:
			fmt.Print("  无效输入，请重新输入\n\n")
		}
	}

	// All fields reviewed
	fmt.Print("\n=== 审核完成 ===\n")
	return rs.saveResults(fieldMappings)
}

// promptNewMapping prompts the user for a new mapping.
func (rs *ReviewSession) promptNewMapping(reader *bufio.Reader, field parser.Field, oldMapping mapper.FieldMapping) (mapper.FieldMapping, error) {
	fmt.Println("\n  请输入新的目标资源类型 (直接回车保留当前值: " + string(oldMapping.TargetResource) + "):")
	resourceInput, _ := reader.ReadString('\n')
	resourceInput = strings.TrimSpace(resourceInput)

	var targetResource mapper.ResourceType
	if resourceInput == "" {
		targetResource = oldMapping.TargetResource
	} else {
		targetResource = mapper.ResourceType(resourceInput)
		if !targetResource.IsValid() {
			return mapper.FieldMapping{}, fmt.Errorf("无效的资源类型: %s", resourceInput)
		}
	}

	fmt.Printf("  请输入新的目标字段名 (直接回车保留当前值: %s): ", oldMapping.TargetField)
	fieldInput, _ := reader.ReadString('\n')
	fieldInput = strings.TrimSpace(fieldInput)

	var targetField string
	if fieldInput == "" {
		targetField = oldMapping.TargetField
	} else {
		targetField = fieldInput
	}

	newMapping, err := mapper.NewFieldMapping(
		field.Name,
		targetResource,
		targetField,
		oldMapping.Confidence,
		oldMapping.ValidationRule,
	)
	if err != nil {
		return mapper.FieldMapping{}, err
	}

	return newMapping, nil
}

// saveResults saves the final review results.
func (rs *ReviewSession) saveResults(fieldMappings map[string]mapper.FieldMapping) error {
	var confirmed []mapper.FieldMapping

	sortedFields := make([]string, 0, len(fieldMappings))
	for name := range fieldMappings {
		sortedFields = append(sortedFields, name)
	}
	sort.Strings(sortedFields)

	for _, name := range sortedFields {
		confirmed = append(confirmed, fieldMappings[name])
	}

	// Save confirmed mappings as JSON
	data, err := json.MarshalIndent(confirmed, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化失败: %v", err)
	}

	outputFile := rs.OutputPath
	if filepath.Ext(outputFile) != ".json" {
		outputFile = outputFile + ".reviewed.json"
	}

	if err := os.WriteFile(outputFile, data, 0644); err != nil {
		return fmt.Errorf("写入文件失败: %v", err)
	}
	fmt.Printf("  已保存到: %s\n", outputFile)

	// Save audit log
	if err := rs.saveAuditLog(); err != nil {
		return fmt.Errorf("保存审计日志失败: %v", err)
	}

	fmt.Printf("  审计日志已保存到: %s\n", rs.AuditLogPath)
	fmt.Printf("\n审核统计: 共 %d 字段, 已确认 %d 映射\n", len(rs.Mappings), len(confirmed))

	return nil
}

// savePartial saves partially reviewed results when user quits early.
func (rs *ReviewSession) savePartial(fieldMappings map[string]mapper.FieldMapping) error {
	return rs.saveResults(fieldMappings)
}

// saveAuditLog saves the audit log to disk.
func (rs *ReviewSession) saveAuditLog() error {
	data, err := json.MarshalIndent(rs.AuditLog, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(rs.AuditLogPath, data, 0644)
}

// ReviewedContract represents the output of a review session.
type ReviewedContract struct {
	ReviewedAt    string             `json:"reviewed_at"`
	TotalFields   int                `json:"total_fields"`
	Confirmed     []mapper.FieldMapping `json:"confirmed_mappings"`
	AuditLog      []AuditEntry       `json:"audit_log"`
}