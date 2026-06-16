package contract

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/mapper"
)

// ContractReport contains all generated contract outputs.
type ContractReport struct {
	Markdown    string
	JSONSchema  string
	HTMLReport  string
	Summary     ContractSummary
	GeneratedAt time.Time
}

// PrintableOptions contains options for printable HTML generation.
type PrintableOptions struct {
	HospitalName string // placeholder <HOSPITAL_NAME>, default "医院名称"
	DocTitle     string
	PageSize     string // "A4" or "Letter", default "A4"
	ShowChecklist bool
}

// ContractSummary contains summary statistics of the contract.
type ContractSummary struct {
	TotalFields     int `json:"total_fields"`
	MappedFields    int `json:"mapped_fields"`
	UnmappedFields  int `json:"unmapped_fields"`
	HighConfidence  int `json:"high_confidence"`
	MediumConfidence int `json:"medium_confidence"`
	LowConfidence   int `json:"low_confidence"`
	NoConfidence    int `json:"no_confidence"`
}

// GenerateMarkdown generates a FHIR contract document in Markdown format.
func GenerateMarkdown(mappings []mapper.FieldMapping) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}

	var sb strings.Builder
	sb.WriteString("# FHIR R4 接口契约文档\n\n")
	sb.WriteString("> 自动生成时间: " + time.Now().Format(time.RFC3339) + "\n")
	sb.WriteString("> 生成工具: FHIR Contract Generator\n\n")

	sb.WriteString("## 字段映射总览\n\n")
	sb.WriteString("| 源字段 | 目标资源 | 目标字段 | 置信度 | 验证规则 |\n")
	sb.WriteString("|--------|----------|----------|--------|----------|\n")

	for _, m := range mappings {
		confLabel := getConfidenceLabel(m.Confidence)
		sb.WriteString(fmt.Sprintf("| %s | %s | %s | %s | %s |\n",
			escapeMarkdown(m.SourceField),
			m.TargetResource,
			escapeMarkdown(m.TargetField),
			confLabel,
			escapeMarkdown(m.ValidationRule),
		))
	}

	sb.WriteString("\n## 按资源类型分组\n\n")

	byResource := groupByResource(mappings)
	for _, resourceType := range sortedResourceTypes(byResource) {
		maps := byResource[resourceType]
		sb.WriteString(fmt.Sprintf("### %s\n\n", resourceType))
		sb.WriteString(fmt.Sprintf("共 %d 个字段映射到 %s\n\n", len(maps), resourceType))

		for _, m := range maps {
			confLabel := getConfidenceLabel(m.Confidence)
			confEmoji := getConfidenceEmoji(m.Confidence)
			sb.WriteString(fmt.Sprintf("- %s %s → **%s** `[%s]`\n",
				confEmoji,
				escapeMarkdown(m.SourceField),
				escapeMarkdown(m.TargetField),
				confLabel,
			))
			if m.ValidationRule != "" {
				sb.WriteString(fmt.Sprintf("  - 验证规则: %s\n", escapeMarkdown(m.ValidationRule)))
			}
		}
		sb.WriteString("\n")
	}

	summary := buildSummary(mappings)
	sb.WriteString("## 统计摘要\n\n")
	sb.WriteString(fmt.Sprintf("- 总字段数: %d\n", summary.TotalFields))
	sb.WriteString(fmt.Sprintf("- 已映射: %d\n", summary.MappedFields))
	sb.WriteString(fmt.Sprintf("- 未映射: %d\n", summary.UnmappedFields))
	sb.WriteString(fmt.Sprintf("- 高置信度: %d\n", summary.HighConfidence))
	sb.WriteString(fmt.Sprintf("- 中置信度: %d\n", summary.MediumConfidence))
	sb.WriteString(fmt.Sprintf("- 低置信度: %d\n", summary.LowConfidence))
	sb.WriteString(fmt.Sprintf("- 无置信度: %d\n", summary.NoConfidence))

	return sb.String(), nil
}

// GenerateJSONSchema generates a FHIR contract document in JSON Schema format.
func GenerateJSONSchema(mappings []mapper.FieldMapping) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}

	schema := buildJSONSchema(mappings)
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON schema: %w", err)
	}
	return string(data), nil
}

// GenerateHTMLReport generates a FHIR contract document in HTML format.
func GenerateHTMLReport(mappings []mapper.FieldMapping) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}

	summary := buildSummary(mappings)
	byResource := groupByResource(mappings)
	resourceRows := ""
	for _, resourceType := range sortedResourceTypes(byResource) {
		maps := byResource[resourceType]
		confBreakdown := countByConfidence(maps)
		resourceRows += fmt.Sprintf(`<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td></tr>`,
			resourceType, len(maps),
			confBreakdown[mapper.ConfidenceHigh],
			confBreakdown[mapper.ConfidenceMedium],
			confBreakdown[mapper.ConfidenceLow],
			confBreakdown[mapper.ConfidenceNone],
		)
	}

	mappingRows := ""
	for _, m := range mappings {
		confClass := getConfidenceCSSClass(m.Confidence)
		confLabel := getConfidenceLabel(m.Confidence)
		mappingRows += fmt.Sprintf(`<tr class="%s">
			<td>%s</td>
			<td>%s</td>
			<td>%s</td>
			<td><span class="badge %s">%s</span></td>
			<td>%s</td>
		</tr>`,
			confClass,
			escapeHTML(m.SourceField),
			m.TargetResource,
			escapeHTML(m.TargetField),
			confClass,
			confLabel,
			escapeHTML(m.ValidationRule),
		)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>FHIR R4 接口契约文档</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; max-width: 1200px; margin: 0 auto; padding: 20px; }
h1 { color: #1a1a2e; border-bottom: 2px solid #16213e; padding-bottom: 10px; }
h2 { color: #16213e; margin-top: 30px; }
table { width: 100%%; border-collapse: collapse; margin: 15px 0; }
th, td { border: 1px solid #ddd; padding: 10px 8px; text-align: left; font-size: 14px; }
th { background: #16213e; color: white; }
tr:nth-child(even) { background: #f5f5f5; }
tr { page-break-inside: avoid; }
table { page-break-inside: auto; }
.badge { padding: 3px 8px; border-radius: 12px; font-size: 12px; font-weight: bold; }
.badge.high { background: #d4edda; color: #155724; }
.badge.medium { background: #fff3cd; color: #856404; }
.badge.low { background: #f8d7da; color: #721c24; }
.badge.none { background: #e2e3e5; color: #383d41; }
.meta { color: #666; font-size: 13px; }
.summary-box { background: #f8f9fa; border: 1px solid #dee2e6; border-radius: 8px; padding: 15px; margin: 20px 0; }
.summary-box h3 { margin-top: 0; }
.summary-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 10px; }
.summary-item { text-align: center; }
.summary-item .num { font-size: 24px; font-weight: bold; color: #16213e; }
.summary-item .label { font-size: 12px; color: #666; }
@media print {
  body { max-width: none; padding: 10px; }
  table { font-size: 11px; }
  @page { margin: 1cm; }
}
</style>
</head>
<body>
<h1>FHIR R4 接口契约文档</h1>
<p class="meta">生成时间: %s | 生成工具: FHIR Contract Generator</p>

<div class="summary-box">
  <h3>统计摘要</h3>
  <div class="summary-grid">
    <div class="summary-item"><div class="num">%d</div><div class="label">总字段数</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">已映射</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">未映射</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">高置信度</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">中置信度</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">低置信度</div></div>
  </div>
</div>

<h2>按资源类型分组</h2>
<table>
<thead><tr><th>资源类型</th><th>映射字段数</th><th>高</th><th>中</th><th>低</th><th>无</th></tr></thead>
<tbody>%s</tbody>
</table>

<h2>完整映射清单</h2>
<table>
<thead><tr><th>源字段</th><th>目标资源</th><th>目标字段</th><th>置信度</th><th>验证规则</th></tr></thead>
<tbody>%s</tbody>
</table>
</body>
</html>`,
		time.Now().Format(time.RFC3339),
		summary.TotalFields, summary.MappedFields, summary.UnmappedFields,
		summary.HighConfidence, summary.MediumConfidence, summary.LowConfidence,
		resourceRows, mappingRows,
	)

	return html, nil
}

// GeneratePrintableHTML generates a print-optimized HTML contract document.
// It includes print CSS, header/footer, page numbers, and handles pagination.
func GeneratePrintableHTML(mappings []mapper.FieldMapping, opts PrintableOptions) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}
	if opts.HospitalName == "" {
		opts.HospitalName = "<HOSPITAL_NAME>"
	}
	if opts.DocTitle == "" {
		opts.DocTitle = "FHIR R4 接口契约文档"
	}
	if opts.PageSize == "" {
		opts.PageSize = "A4"
	}

	summary := buildSummary(mappings)
	byResource := groupByResource(mappings)

	// Build resource breakdown table
	resourceRows := ""
	for _, resourceType := range sortedResourceTypes(byResource) {
		maps := byResource[resourceType]
		confBreakdown := countByConfidence(maps)
		resourceRows += fmt.Sprintf(`<tr><td>%s</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td><td>%d</td></tr>`,
			resourceType, len(maps),
			confBreakdown[mapper.ConfidenceHigh],
			confBreakdown[mapper.ConfidenceMedium],
			confBreakdown[mapper.ConfidenceLow],
			confBreakdown[mapper.ConfidenceNone],
		)
	}

	// Build field mapping table rows
	mappingRows := ""
	for i, m := range mappings {
		confClass := getConfidenceCSSClass(m.Confidence)
		confLabel := getConfidenceLabel(m.Confidence)
		checkCell := ""
		if opts.ShowChecklist {
			checkCell = fmt.Sprintf(`<td class="check-cell"><input type="checkbox" id="cb%d"></td>`, i)
		}
		mappingRows += fmt.Sprintf(`<tr class="%s" data-field-index="%d">
			%s
			<td class="row-num">%d</td>
			<td>%s</td>
			<td>%s</td>
			<td>%s</td>
			<td><span class="badge %s">%s</span></td>
			<td>%s</td>
		</tr>`,
			confClass, i,
			checkCell,
			i+1,
			escapeHTML(m.SourceField),
			m.TargetResource,
			escapeHTML(m.TargetField),
			confClass,
			confLabel,
			escapeHTML(m.ValidationRule),
		)
	}

	// Checklist section
	checklistSection := ""
	if opts.ShowChecklist {
		checklistSection = fmt.Sprintf(`
<h2>审核清单</h2>
<div class="checklist-toolbar">
  <button onclick="checkAll()">全选</button>
  <button onclick="uncheckAll()">取消全选</button>
  <span id="check-count">已勾选: 0 / %d</span>
</div>
<table class="checklist-table">
<thead><tr>
  <th class="check-col"></th>
  <th>#</th>
  <th>源字段</th>
  <th>目标资源</th>
  <th>目标字段</th>
  <th>置信度</th>
  <th>验证规则</th>
</tr></thead>
<tbody>%s</tbody>
</table>`, len(mappings), mappingRows)
	}

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>%s</title>
<style>
* { box-sizing: border-box; }
body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Microsoft YaHei', sans-serif;
  max-width: 1100px;
  margin: 0 auto;
  padding: 20px;
  color: #333;
  font-size: 14px;
}
h1 {
  color: #1a1a2e;
  border-bottom: 2px solid #16213e;
  padding-bottom: 10px;
  margin-bottom: 20px;
}
h2 { color: #16213e; margin-top: 35px; border-left: 4px solid #16213e; padding-left: 10px; }

/* ── Print header / footer ── */
.print-header {
  display: none;
  width: 100%%;
  border-bottom: 1px solid #ccc;
  padding-bottom: 8px;
  margin-bottom: 20px;
  font-size: 12px;
  color: #555;
}
.print-footer {
  display: none;
  width: 100%%;
  border-top: 1px solid #ccc;
  padding-top: 8px;
  margin-top: 20px;
  font-size: 12px;
  color: #555;
  text-align: center;
}

/* ── Tables ── */
table {
  width: 100%%;
  border-collapse: collapse;
  margin: 15px 0;
  page-break-inside: auto;
}
thead { display: table-header-group; }
th, td {
  border: 1px solid #ddd;
  padding: 8px 6px;
  text-align: left;
  font-size: 13px;
  vertical-align: middle;
}
th { background: #16213e; color: white; }
tr:nth-child(even) { background: #f5f5f5; }
tr { page-break-inside: avoid; page-break-after: auto; }

/* ── Badges ── */
.badge {
  padding: 3px 8px;
  border-radius: 12px;
  font-size: 12px;
  font-weight: bold;
  white-space: nowrap;
}
.badge.high { background: #d4edda; color: #155724; }
.badge.medium { background: #fff3cd; color: #856404; }
.badge.low { background: #f8d7da; color: #721c24; }
.badge.none { background: #e2e3e5; color: #383d41; }

/* ── Summary ── */
.meta { color: #666; font-size: 13px; margin-bottom: 20px; }
.summary-box {
  background: #f8f9fa;
  border: 1px solid #dee2e6;
  border-radius: 8px;
  padding: 15px;
  margin: 20px 0;
}
.summary-box h3 { margin-top: 0; }
.summary-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}
.summary-item { text-align: center; }
.summary-item .num { font-size: 24px; font-weight: bold; color: #16213e; }
.summary-item .label { font-size: 12px; color: #666; }

/* ── Row number column ── */
.row-num { width: 40px; text-align: right; color: #888; font-size: 12px; }

/* ── Checklist ── */
.checklist-toolbar {
  margin: 10px 0;
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}
.checklist-toolbar button {
  padding: 4px 12px;
  border: 1px solid #16213e;
  background: #16213e;
  color: white;
  border-radius: 4px;
  cursor: pointer;
  font-size: 13px;
}
.checklist-toolbar button:hover { background: #2c3e50; }
.checklist-table { margin-top: 10px; }
.check-col { width: 40px; text-align: center; }
.check-cell { text-align: center; }
#check-count { font-size: 13px; color: #555; margin-left: 10px; }

/* ── Print page groups (force header/footer on each printed page) ── */
.resource-group {
  page-break-before: auto;
  page-break-after: auto;
}

/* ── Print styles ── */
@media print {
  @page {
    size: %s;
    margin: 1.5cm 1.2cm 1.5cm 1.2cm;
  }

  .print-header {
    display: block;
    position: running(header);
  }
  .print-footer {
    display: block;
    position: running(footer);
    text-align: right;
  }

  /* Page number in footer via CSS counter */
  .page-num:before {
    content: "第 " counter(page) " 页 / 共 " counter(pages) " 页";
    font-size: 11px;
    color: #666;
  }

  body {
    padding: 0;
    font-size: 12px;
  }
  table { font-size: 11px; }
  th, td { padding: 5px 4px; }
  tr { page-break-inside: avoid; }
  h1 { font-size: 18px; }
  h2 { font-size: 15px; page-break-after: avoid; }
  .checklist-toolbar { display: none; }
  .check-col { display: table-cell; }
  .check-cell { display: table-cell; }

  /* Show print header/footer via CSS content */
  .print-header::before { content: "%s  |  %s  |  " attr(data-date); }
  .print-footer::before { content: ""; }

  /* Pagination: ensure table rows don't get split across pages */
  tr { page-break-inside: avoid; page-break-after: auto; }
  thead { display: table-header-group; }
  tfoot { display: table-footer-group; }
}
</style>
</head>
<body>
<div class="print-header" data-date="%s">
  <span>%s</span>
</div>
<div class="print-footer">
  <span class="page-num"></span>
</div>

<h1>%s</h1>
<p class="meta">生成时间: %v &nbsp;|&nbsp; 生成工具: FHIR Contract Generator</p>

<div class="summary-box">
  <h3>统计摘要</h3>
  <div class="summary-grid">
    <div class="summary-item"><div class="num">%d</div><div class="label">总字段数</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">已映射</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">未映射</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">高置信度</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">中置信度</div></div>
    <div class="summary-item"><div class="num">%d</div><div class="label">低置信度</div></div>
  </div>
</div>

<h2>按资源类型分组</h2>
<table>
<thead><tr><th>资源类型</th><th>映射字段数</th><th>高</th><th>中</th><th>低</th><th>无</th></tr></thead>
<tbody>%s</tbody>
</table>

<h2>完整映射清单</h2>
<table>
<thead><tr>
  <th class="check-col"></th>
  <th>#</th>
  <th>源字段</th>
  <th>目标资源</th>
  <th>目标字段</th>
  <th>置信度</th>
  <th>验证规则</th>
</tr></thead>
<tbody>%s</tbody>
</table>

%s
</body>
</html>`,
		opts.PageSize,
		opts.HospitalName, opts.DocTitle,
		time.Now().Format("2006-01-02 15:04"),
		opts.HospitalName,
		opts.DocTitle,
		time.Now().Format("2006-01-02 15:04"),
		summary.TotalFields, summary.MappedFields, summary.UnmappedFields,
		summary.HighConfidence, summary.MediumConfidence, summary.LowConfidence,
		resourceRows, mappingRows,
		checklistSection,
	)

	return html, nil
}

// ExportChecklist exports a standalone HTML checklist for audit/review purposes.
func ExportChecklist(mappings []mapper.FieldMapping, hospitalName string) (string, error) {
	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings provided")
	}
	if hospitalName == "" {
		hospitalName = "<HOSPITAL_NAME>"
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<title>契约审核清单 - %s</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Microsoft YaHei', sans-serif; max-width: 1100px; margin: 0 auto; padding: 20px; font-size: 14px; }
h1 { color: #1a1a2e; border-bottom: 2px solid #16213e; padding-bottom: 10px; font-size: 18px; }
.toolbar { margin: 15px 0; display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
.toolbar button { padding: 6px 14px; border: 1px solid #16213e; background: #16213e; color: white; border-radius: 4px; cursor: pointer; }
.toolbar button:hover { background: #2c3e50; }
.toolbar span { margin-left: 15px; color: #555; font-size: 13px; }
table { width: 100%%; border-collapse: collapse; margin-top: 10px; }
th, td { border: 1px solid #ddd; padding: 8px 6px; text-align: left; font-size: 13px; vertical-align: middle; }
th { background: #16213e; color: white; }
tr:nth-child(even) { background: #f5f5f5; }
tr { page-break-inside: avoid; }
.check-col { width: 40px; text-align: center; }
.row-num { width: 40px; text-align: right; color: #888; font-size: 12px; }
.badge { padding: 3px 8px; border-radius: 12px; font-size: 12px; font-weight: bold; }
.badge.high { background: #d4edda; color: #155724; }
.badge.medium { background: #fff3cd; color: #856404; }
.badge.low { background: #f8d7da; color: #721c24; }
.badge.none { background: #e2e3e5; color: #383d41; }
.meta { color: #666; font-size: 13px; margin-bottom: 15px; }
.summary-strip { display: flex; gap: 20px; flex-wrap: wrap; margin: 10px 0; font-size: 13px; color: #555; }
.summary-strip strong { color: #16213e; }
@media print {
  @page { size: A4; margin: 1cm; }
  .toolbar { display: none; }
  tr { page-break-inside: avoid; }
  .check-col { display: table-cell; }
}
</style>
</head>
<body>
<h1>FHIR 契约审核清单</h1>
<p class="meta">机构: %s &nbsp;|&nbsp; 生成时间: %v</p>

<div class="summary-strip">
  <span><strong>总字段数:</strong> %d</span>
  <span><strong>高置信度:</strong> %d</span>
  <span><strong>中置信度:</strong> %d</span>
  <span><strong>低置信度:</strong> %d</span>
  <span><strong>无置信度:</strong> %d</span>
</div>

<div class="toolbar">
  <button onclick="checkAll()">全选</button>
  <button onclick="uncheckAll()">取消全选</button>
  <span id="check-count">已勾选: 0 / %d / %s</span>
</div>

<table>
<thead><tr>
  <th class="check-col"><input type="checkbox" id="select-all" onclick="toggleAll(this)"></th>
  <th>#</th>
  <th>源字段</th>
  <th>目标资源</th>
  <th>目标字段</th>
  <th>置信度</th>
  <th>验证规则</th>
  <th>审核备注</th>
</tr></thead>
<tbody>
`, hospitalName, time.Now().Format("2006-01-02 15:04"), len(mappings),
		countConfidenceLevel(mappings, mapper.ConfidenceHigh),
		countConfidenceLevel(mappings, mapper.ConfidenceMedium),
		countConfidenceLevel(mappings, mapper.ConfidenceLow),
		countConfidenceLevel(mappings, mapper.ConfidenceNone),
		len(mappings),
		" ",
	))

	for i, m := range mappings {
		confClass := getConfidenceCSSClass(m.Confidence)
		confLabel := getConfidenceLabel(m.Confidence)
		sb.WriteString(fmt.Sprintf(`<tr>
  <td class="check-col"><input type="checkbox" class="row-check" id="cb%d" onclick="updateCount()"></td>
  <td class="row-num">%d</td>
  <td>%s</td>
  <td>%s</td>
  <td>%s</td>
  <td><span class="badge %s">%s</span></td>
  <td>%s</td>
  <td style="min-width:150px;"><!-- 审核备注: --></td>
</tr>`, i, i+1,
			escapeHTML(m.SourceField),
			m.TargetResource,
			escapeHTML(m.TargetField),
			confClass, confLabel,
			escapeHTML(m.ValidationRule),
		))
	}

	sb.WriteString(`</tbody>
</table>

<script>
function checkAll() {
  document.querySelectorAll('.row-check').forEach(cb => cb.checked = true);
  updateCount();
}
function uncheckAll() {
  document.querySelectorAll('.row-check').forEach(cb => cb.checked = false);
  updateCount();
}
function toggleAll(master) {
  document.querySelectorAll('.row-check').forEach(cb => cb.checked = master.checked);
  updateCount();
}
function updateCount() {
  const total = document.querySelectorAll('.row-check').length;
  const checked = document.querySelectorAll('.row-check:checked').length;
  document.getElementById('check-count').textContent = '已勾选: ' + checked + ' / ' + total;
}
document.addEventListener('DOMContentLoaded', updateCount);
</script>
</body>
</html>`)

	return sb.String(), nil
}

// Helper functions

func getConfidenceLabel(conf mapper.ConfidenceScore) string {
	switch conf {
	case mapper.ConfidenceHigh:
		return "高"
	case mapper.ConfidenceMedium:
		return "中"
	case mapper.ConfidenceLow:
		return "低"
	default:
		return "无"
	}
}

func getConfidenceEmoji(conf mapper.ConfidenceScore) string {
	switch conf {
	case mapper.ConfidenceHigh:
		return "✅"
	case mapper.ConfidenceMedium:
		return "⚠️"
	case mapper.ConfidenceLow:
		return "❌"
	default:
		return "➖"
	}
}

func getConfidenceCSSClass(conf mapper.ConfidenceScore) string {
	switch conf {
	case mapper.ConfidenceHigh:
		return "high"
	case mapper.ConfidenceMedium:
		return "medium"
	case mapper.ConfidenceLow:
		return "low"
	default:
		return "none"
	}
}

func groupByResource(mappings []mapper.FieldMapping) map[mapper.ResourceType][]mapper.FieldMapping {
	result := make(map[mapper.ResourceType][]mapper.FieldMapping)
	for _, m := range mappings {
		result[m.TargetResource] = append(result[m.TargetResource], m)
	}
	return result
}

func sortedResourceTypes(m map[mapper.ResourceType][]mapper.FieldMapping) []mapper.ResourceType {
	types := make([]mapper.ResourceType, 0, len(m))
	for k := range m {
		types = append(types, k)
	}
	sort.Slice(types, func(i, j int) bool {
		return types[i] < types[j]
	})
	return types
}

func countByConfidence(mappings []mapper.FieldMapping) map[mapper.ConfidenceScore]int {
	counts := make(map[mapper.ConfidenceScore]int)
	for _, m := range mappings {
		counts[m.Confidence]++
	}
	return counts
}

func countConfidenceLevel(mappings []mapper.FieldMapping, level mapper.ConfidenceScore) int {
	count := 0
	for _, m := range mappings {
		if m.Confidence == level {
			count++
		}
	}
	return count
}

func buildSummary(mappings []mapper.FieldMapping) ContractSummary {
	s := ContractSummary{TotalFields: len(mappings), MappedFields: len(mappings)}
	for _, m := range mappings {
		switch m.Confidence {
		case mapper.ConfidenceHigh:
			s.HighConfidence++
		case mapper.ConfidenceMedium:
			s.MediumConfidence++
		case mapper.ConfidenceLow:
			s.LowConfidence++
		default:
			s.NoConfidence++
		}
	}
	return s
}

func escapeMarkdown(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

func buildJSONSchema(mappings []mapper.FieldMapping) map[string]interface{} {
	properties := make(map[string]interface{})
	required := make([]string, 0)
	fhirResources := make(map[string][]string)

	for _, m := range mappings {
		key := fmt.Sprintf("%s_%s", m.SourceField, m.TargetField)
		resourceKey := string(m.TargetResource)

		fhirResources[resourceKey] = append(fhirResources[resourceKey], m.TargetField)

		schemaEntry := map[string]interface{}{
			"description": fmt.Sprintf("映射自源字段 %s (置信度: %s)", m.SourceField, getConfidenceLabel(m.Confidence)),
			"type":        inferJSONType(m.TargetField),
		}
		if m.ValidationRule != "" {
			schemaEntry["x-validation"] = m.ValidationRule
		}
		properties[key] = schemaEntry
		required = append(required, key)
	}

	return map[string]interface{}{
		"$schema":         "http://json-schema.org/draft-07/schema#",
		"title":           "FHIR R4 Contract Schema",
		"description":     fmt.Sprintf("FHIR R4 接口契约文档 - 生成时间: %s", time.Now().Format(time.RFC3339)),
		"type":            "object",
		"properties":      properties,
		"required":       required,
		"x-fhir-resources": fhirResources,
		"x-total-fields":  len(mappings),
	}
}

func inferJSONType(fieldName string) string {
	fieldLower := strings.ToLower(fieldName)
	if strings.Contains(fieldLower, "date") || strings.Contains(fieldLower, "time") {
		return "string"
	}
	if strings.Contains(fieldLower, "count") || strings.Contains(fieldLower, "num") || strings.Contains(fieldLower, "age") {
		return "number"
	}
	if strings.Contains(fieldLower, "flag") || strings.Contains(fieldLower, "bool") {
		return "boolean"
	}
	return "string"
}