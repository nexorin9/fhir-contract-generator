package contract

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

// Language represents the output language for contract documents.
type Language string

const (
	LangZH Language = "zh"
	LangEN Language = "en"
)

// fhirTerminologyMap maps FHIR English terminology to localized descriptions.
// Keys are lowercase to enable case-insensitive lookup via strings.ToLower.
var fhirTerminologyMap = map[string]map[Language]string{
	// Resource types (keys are lowercase)
	"patient": {
		LangZH: "患者",
		LangEN: "Patient",
	},
	"observation": {
		LangZH: "观测/检验结果",
		LangEN: "Observation",
	},
	"labresult": {
		LangZH: "检验结果",
		LangEN: "Lab Result",
	},
	"diagnosticreport": {
		LangZH: "诊断报告",
		LangEN: "Diagnostic Report",
	},
	"specimen": {
		LangZH: "样本",
		LangEN: "Specimen",
	},
	"organization": {
		LangZH: "机构组织",
		LangEN: "Organization",
	},
	"practitioner": {
		LangZH: "执业医师",
		LangEN: "Practitioner",
	},
	"device": {
		LangZH: "医疗设备",
		LangEN: "Device",
	},
	// Common FHIR fields
	"status": {
		LangZH: "状态",
		LangEN: "status",
	},
	"code": {
		LangZH: "代码/编码",
		LangEN: "code",
	},
	"value": {
		LangZH: "值",
		LangEN: "value",
	},
	"dataabsentreason": {
		LangZH: "数据缺失原因",
		LangEN: "data absent reason",
	},
	"effectivedatetime": {
		LangZH: "有效日期时间",
		LangEN: "effective date/time",
	},
	"issued": {
		LangZH: "发布时间",
		LangEN: "issued",
	},
	"performer": {
		LangZH: "执行者",
		LangEN: "performer",
	},
	"interpretation": {
		LangZH: "解读/判读",
		LangEN: "interpretation",
	},
	"referencerange": {
		LangZH: "参考范围",
		LangEN: "reference range",
	},
	"component": {
		LangZH: "成分/组件",
		LangEN: "component",
	},
	"category": {
		LangZH: "类别",
		LangEN: "category",
	},
	"subject": {
		LangZH: "受试者/主题",
		LangEN: "subject",
	},
	"encounter": {
		LangZH: "就诊/就诊经历",
		LangEN: "encounter",
	},
	// Confidence labels (keys are lowercase)
	"high": {
		LangZH: "高",
		LangEN: "High",
	},
	"medium": {
		LangZH: "中",
		LangEN: "Medium",
	},
	"low": {
		LangZH: "低",
		LangEN: "Low",
	},
	"none": {
		LangZH: "无",
		LangEN: "None",
	},
}

// localizedSectionTitles for Markdown sections.
var localizedSectionTitles = map[Language]map[string]string{
	LangZH: {
		"contract_title":   "FHIR R4 接口契约文档",
		"overview":         "字段映射总览",
		"by_resource":      "按资源类型分组",
		"summary":         "统计摘要",
		"total_fields":     "总字段数",
		"mapped_fields":    "已映射",
		"unmapped_fields": "未映射",
		"high_conf":       "高置信度",
		"medium_conf":     "中置信度",
		"low_conf":        "低置信度",
		"no_conf":         "无置信度",
		"source_field":    "源字段",
		"target_resource": "目标资源",
		"target_field":   "目标字段",
		"confidence":      "置信度",
		"validation_rule": "验证规则",
		"generated_at":     "自动生成时间",
		"generator":       "生成工具",
		"mapped_to":       "个字段映射到",
	},
	LangEN: {
		"contract_title":   "FHIR R4 Interface Contract Document",
		"overview":         "Field Mapping Overview",
		"by_resource":      "Grouped by Resource Type",
		"summary":         "Summary Statistics",
		"total_fields":    "Total Fields",
		"mapped_fields":    "Mapped Fields",
		"unmapped_fields": "Unmapped Fields",
		"high_conf":       "High Confidence",
		"medium_conf":     "Medium Confidence",
		"low_conf":        "Low Confidence",
		"no_conf":         "No Confidence",
		"source_field":    "Source Field",
		"target_resource": "Target Resource",
		"target_field":    "Target Field",
		"confidence":      "Confidence",
		"validation_rule": "Validation Rule",
		"generated_at":     "Auto-generated at",
		"generator":       "Generator",
		"mapped_to":       "field(s) mapped to",
	},
}

// LocalizeTerm returns the localized FHIR term for the given language.
// Falls back to English term if no translation is available.
func LocalizeTerm(term string, lang Language) string {
	termLower := strings.ToLower(term)
	if translations, ok := fhirTerminologyMap[termLower]; ok {
		if tr, ok := translations[lang]; ok && tr != "" {
			return tr
		}
	}
	// Fallback: check original case
	if translations, ok := fhirTerminologyMap[term]; ok {
		if tr, ok := translations[lang]; ok && tr != "" {
			return tr
		}
	}
	// No translation found — fallback to English
	return term
}

// GetSectionTitle returns the localized section title.
func GetSectionTitle(key string, lang Language) string {
	if lang == LangEN {
		if title, ok := localizedSectionTitles[LangEN][key]; ok {
			return title
		}
	}
	if lang == LangZH {
		if title, ok := localizedSectionTitles[LangZH][key]; ok {
			return title
		}
	}
	return key
}

// ValidateLanguage checks if the language code is valid.
func ValidateLanguage(lang string) bool {
	return lang == "zh" || lang == "en"
}

// GenerateMarkdownLocalized generates a localized Markdown contract.
func GenerateMarkdownLocalized(mappings []mapper.FieldMapping, lang string) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}
	if !ValidateLanguage(lang) {
		return "", fmt.Errorf("unsupported language: %s (supported: zh, en)", lang)
	}

	language := Language(lang)
	t := func(key string) string { return GetSectionTitle(key, language) }

	var sb strings.Builder
	sb.WriteString("# " + t("contract_title") + "\n\n")
	sb.WriteString("> " + t("generated_at") + ": " + time.Now().Format(time.RFC3339) + "\n")
	sb.WriteString("> " + t("generator") + ": FHIR Contract Generator\n\n")

	sb.WriteString("## " + t("overview") + "\n\n")
	sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
		t("source_field"), t("target_resource"), t("target_field"), t("confidence"), t("validation_rule")))
	sb.WriteString("|--------|----------|----------|--------|----------|\n")

	for _, m := range mappings {
		confLabel := LocalizeTerm(mapper.GetConfidenceLabel(m.Confidence), language)
		srcField := escapeMarkdown(m.SourceField)
		tgtResource := LocalizeTerm(string(m.TargetResource), language)
		tgtField := escapeMarkdown(m.TargetField)
		valRule := escapeMarkdown(m.ValidationRule)
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
			srcField, tgtResource, tgtField, confLabel, valRule))
	}

	sb.WriteString("\n## " + t("by_resource") + "\n\n")

	byResource := groupByResource(mappings)
	for _, resourceType := range sortedResourceTypes(byResource) {
		maps := byResource[resourceType]
		resourceLabel := LocalizeTerm(string(resourceType), language)
		sb.WriteString(fmt.Sprintf("### %s\n\n", resourceLabel))
		sb.WriteString(fmt.Sprintf("共 %d %s %s\n\n", len(maps), resourceLabel, t("mapped_to")))

		for _, m := range maps {
			confLabel := LocalizeTerm(mapper.GetConfidenceLabel(m.Confidence), language)
			confEmoji := getConfidenceEmoji(m.Confidence)
			sb.WriteString(fmt.Sprintf("- %s %s → **%s** `[%s]`\n",
				confEmoji,
				escapeMarkdown(m.SourceField),
				escapeMarkdown(m.TargetField),
				confLabel,
			))
			if m.ValidationRule != "" {
				sb.WriteString(fmt.Sprintf("  - %s: %s\n", t("validation_rule"), escapeMarkdown(m.ValidationRule)))
			}
		}
		sb.WriteString("\n")
	}

	summary := buildSummary(mappings)
	sb.WriteString("## " + t("summary") + "\n\n")
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("total_fields"), summary.TotalFields))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("mapped_fields"), summary.MappedFields))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("unmapped_fields"), summary.UnmappedFields))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("high_conf"), summary.HighConfidence))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("medium_conf"), summary.MediumConfidence))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("low_conf"), summary.LowConfidence))
	sb.WriteString(fmt.Sprintf("- %s: %d\n", t("no_conf"), summary.NoConfidence))

	return sb.String(), nil
}

// GenerateJSONSchemaLocalized generates a localized JSON Schema contract.
func GenerateJSONSchemaLocalized(mappings []mapper.FieldMapping, lang string) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}
	if !ValidateLanguage(lang) {
		return "", fmt.Errorf("unsupported language: %s (supported: zh, en)", lang)
	}

	language := Language(lang)

	schema := buildJSONSchemaLocalized(mappings, language)
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON schema: %w", err)
	}
	return string(data), nil
}

func buildJSONSchemaLocalized(mappings []mapper.FieldMapping, lang Language) map[string]interface{} {
	properties := make(map[string]interface{})
	required := make([]string, 0)
	fhirResources := make(map[string][]string)

	for _, m := range mappings {
		key := fmt.Sprintf("%s_%s", m.SourceField, m.TargetField)
		resourceKey := string(m.TargetResource)
		resourceLabel := LocalizeTerm(resourceKey, lang)
		confLabel := LocalizeTerm(mapper.GetConfidenceLabel(m.Confidence), lang)
		desc := fmt.Sprintf("映射自源字段 %s (置信度: %s)", m.SourceField, confLabel)
		if lang == LangEN {
			desc = fmt.Sprintf("Mapped from source field %s (confidence: %s)", m.SourceField, confLabel)
		}

		fhirResources[resourceLabel] = append(fhirResources[resourceLabel], m.TargetField)

		schemaEntry := map[string]interface{}{
			"description": desc,
			"type":        inferJSONType(m.TargetField),
		}
		if m.ValidationRule != "" {
			schemaEntry["x-validation"] = m.ValidationRule
		}
		properties[key] = schemaEntry
		required = append(required, key)
	}

	title := "FHIR R4 Contract Schema"
	descText := fmt.Sprintf("FHIR R4 接口契约文档 - 生成时间: %s", time.Now().Format(time.RFC3339))
	if lang == LangEN {
		title = "FHIR R4 Contract Schema"
		descText = fmt.Sprintf("FHIR R4 Interface Contract Document - Generated at: %s", time.Now().Format(time.RFC3339))
	}

	return map[string]interface{}{
		"$schema":              "http://json-schema.org/draft-07/schema#",
		"title":               title,
		"description":          descText,
		"type":                "object",
		"properties":          properties,
		"required":            required,
		"x-fhir-resources":     fhirResources,
		"x-total-fields":      len(mappings),
		"x-output-language":   string(lang),
	}
}