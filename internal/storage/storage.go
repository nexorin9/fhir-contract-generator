package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// ContractRecord represents a single contract version stored in the database.
type ContractRecord struct {
	ID         string    `json:"id"`
	InputHash  string    `json:"input_hash"`
	OutputHash string    `json:"output_hash"`
	Summary    string    `json:"summary"`
	CreatedAt  time.Time `json:"created_at"`
}

var (
	ErrContractNotFound = errors.New("contract not found")
	ErrInvalidID        = errors.New("invalid contract id")
	ErrSameVersion      = errors.New("cannot compare a version with itself")
)

// DB wraps the SQLite database connection.
type DB struct {
	conn *sql.DB
}

// New opens (or creates) a SQLite database at the given path and returns a *DB
// with the schema already applied.
func New(dbPath string) (*DB, error) {
	if dbPath == "" {
		return nil, fmt.Errorf("database path cannot be empty")
	}

	// Ensure parent directory exists
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}
	if err := db.applySchema(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to apply schema: %w", err)
	}

	return db, nil
}

// applySchema runs the embedded DDL from schema.sql.
func (db *DB) applySchema() error {
	schema := `
CREATE TABLE IF NOT EXISTS contract_versions (
    id          TEXT PRIMARY KEY,
    input_hash  TEXT NOT NULL,
    output_hash TEXT NOT NULL,
    summary     TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_contract_created_at ON contract_versions(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_contract_input_hash  ON contract_versions(input_hash);
`
	_, err := db.conn.Exec(schema)
	return err
}

// InitDB is a convenience alias for New — it creates/opens the database and
// returns the handle. Deprecated: use New directly.
func InitDB(dbPath string) (*DB, error) {
	return New(dbPath)
}

// Close closes the underlying database connection.
func (db *DB) Close() error {
	return db.conn.Close()
}

// SaveContract persists a new contract version and returns its assigned ID.
// The inputHash and outputHash are computed by the caller (e.g. SHA-256).
func (db *DB) SaveContract(inputHash, outputHash string, summary string) error {
	if inputHash == "" {
		return fmt.Errorf("inputHash cannot be empty")
	}
	if outputHash == "" {
		return fmt.Errorf("outputHash cannot be empty")
	}

	id := generateID(inputHash, outputHash)
	createdAt := time.Now().Format(time.RFC3339)

	_, err := db.conn.Exec(
		`INSERT INTO contract_versions (id, input_hash, output_hash, summary, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		id, inputHash, outputHash, summary, createdAt,
	)
	if err != nil {
		// Treat a duplicate ID as a conflict rather than a panic
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			return fmt.Errorf("contract with this hash pair already exists: %w", err)
		}
		return fmt.Errorf("failed to save contract: %w", err)
	}
	return nil
}

// GetContract retrieves a single contract version by ID.
// Returns ErrContractNotFound if the ID does not exist.
func (db *DB) GetContract(id string) (*ContractRecord, error) {
	if id == "" {
		return nil, ErrInvalidID
	}

	row := db.conn.QueryRow(
		`SELECT id, input_hash, output_hash, summary, created_at
		 FROM contract_versions WHERE id = ?`,
		id,
	)

	var rec ContractRecord
	var createdAtStr string
	err := row.Scan(&rec.ID, &rec.InputHash, &rec.OutputHash, &rec.Summary, &createdAtStr)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrContractNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get contract: %w", err)
	}

	rec.CreatedAt, err = time.Parse(time.RFC3339, createdAtStr)
	if err != nil {
		rec.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
	}

	return &rec, nil
}

// ListContracts returns the most recent 'limit' contract versions,
// ordered by created_at descending. Pass limit <= 0 to get all records.
func (db *DB) ListContracts(limit int) ([]*ContractRecord, error) {
	query := `SELECT id, input_hash, output_hash, summary, created_at
	         FROM contract_versions ORDER BY created_at DESC`
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list contracts: %w", err)
	}
	defer rows.Close()

	var records []*ContractRecord
	for rows.Next() {
		var rec ContractRecord
		var createdAtStr string
		if err := rows.Scan(&rec.ID, &rec.InputHash, &rec.OutputHash, &rec.Summary, &createdAtStr); err != nil {
			return nil, fmt.Errorf("failed to scan contract row: %w", err)
		}
		rec.CreatedAt, _ = time.Parse(time.RFC3339, createdAtStr)
		if rec.CreatedAt.IsZero() {
			rec.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAtStr)
		}
		records = append(records, &rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating contract rows: %w", err)
	}

	return records, nil
}

// CompareContracts returns a human-readable diff between two contract versions.
// Returns ErrContractNotFound if either ID is missing.
// Returns ErrSameVersion if both IDs are identical.
func (db *DB) CompareContracts(id1, id2 string) (string, error) {
	if id1 == "" || id2 == "" {
		return "", ErrInvalidID
	}
	if id1 == id2 {
		return "", ErrSameVersion
	}

	rec1, err := db.GetContract(id1)
	if errors.Is(err, ErrContractNotFound) {
		return "", fmt.Errorf("%w: %s", ErrContractNotFound, id1)
	}
	if err != nil {
		return "", err
	}

	rec2, err := db.GetContract(id2)
	if errors.Is(err, ErrContractNotFound) {
		return "", fmt.Errorf("%w: %s", ErrContractNotFound, id2)
	}
	if err != nil {
		return "", err
	}

	return buildDiff(rec1, rec2), nil
}

// generateID creates a deterministic ID from the input/output hash pair.
func generateID(inputHash, outputHash string) string {
	return fmt.Sprintf("cv-%s-%s", inputHash[:16], outputHash[:16])
}

// buildDiff produces a side-by-side text diff between two contract records.
func buildDiff(a, b *ContractRecord) string {
	var sb strings.Builder

	sb.WriteString("┌─────────────────────────────────────────────────────────┐\n")
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "契约版本比对"))
	sb.WriteString("├─────────────────────────────────────────────────────────┤\n")
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "版本 A: "+a.ID))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "创建时间: "+a.CreatedAt.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "输入Hash: "+a.InputHash))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "输出Hash: "+a.OutputHash))
	sb.WriteString("├─────────────────────────────────────────────────────────┤\n")
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "版本 B: "+b.ID))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "创建时间: "+b.CreatedAt.Format("2006-01-02 15:04:05")))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "输入Hash: "+b.InputHash))
	sb.WriteString(fmt.Sprintf("│ %-57s│\n", "输出Hash: "+b.OutputHash))
	sb.WriteString("├─────────────────────────────────────────────────────────┤\n")

	// Field-level comparison
	diffs := 0
	diffLines := []string{}

	compareField(&diffLines, &diffs, "输入Hash", a.InputHash, b.InputHash)
	compareField(&diffLines, &diffs, "输出Hash", a.OutputHash, b.OutputHash)
	compareField(&diffLines, &diffs, "摘要", a.Summary, b.Summary)

	if diffs == 0 {
		sb.WriteString("│ ✅ 两条记录完全一致                                       │\n")
	} else {
		for _, line := range diffLines {
			sb.WriteString(fmt.Sprintf("│ %-57s│\n", line))
		}
	}

	sb.WriteString("└─────────────────────────────────────────────────────────┘\n")
	sb.WriteString(fmt.Sprintf("差异字段数: %d\n", diffs))

	return sb.String()
}

func compareField(lines *[]string, count *int, label, aVal, bVal string) {
	if aVal != bVal {
		*lines = append(*lines, fmt.Sprintf("❌ %s 不同", label))
		*lines = append(*lines, fmt.Sprintf("   A: %s", truncate(aVal, 50)))
		*lines = append(*lines, fmt.Sprintf("   B: %s", truncate(bVal, 50)))
		*count++
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "…"
}

// DiffType represents the type of a diff line.
type DiffType string

const (
	DiffTypeAdded    DiffType = "added"
	DiffTypeDeleted  DiffType = "deleted"
	DiffTypeModified DiffType = "modified"
	DiffTypeUnchanged DiffType = "unchanged"
)

// DiffLine represents a single line in a side-by-side diff view.
type DiffLine struct {
	LineNumber int
	Left      string
	Right     string
	DiffType  DiffType
}

// DiffView contains the full side-by-side diff between two contract versions.
type DiffView struct {
	ID1      string
	ID2      string
	Lines    []DiffLine
	Summary  string
}

// ChangeStats contains statistics about the differences between two versions.
type ChangeStats struct {
	TotalFields   int
	Added         int
	Deleted       int
	Modified      int
	Unchanged     int
	ChangedPct    float64
}

// SideBySideDiff returns a structured DiffView for two contract versions.
// Returns ErrContractNotFound if either ID is missing.
// Returns ErrSameVersion if both IDs are identical.
func (db *DB) SideBySideDiff(id1, id2 string) (DiffView, error) {
	if id1 == "" || id2 == "" {
		return DiffView{}, ErrInvalidID
	}
	if id1 == id2 {
		return DiffView{}, ErrSameVersion
	}

	rec1, err := db.GetContract(id1)
	if errors.Is(err, ErrContractNotFound) {
		return DiffView{}, fmt.Errorf("%w: %s", ErrContractNotFound, id1)
	}
	if err != nil {
		return DiffView{}, err
	}

	rec2, err := db.GetContract(id2)
	if errors.Is(err, ErrContractNotFound) {
		return DiffView{}, fmt.Errorf("%w: %s", ErrContractNotFound, id2)
	}
	if err != nil {
		return DiffView{}, err
	}

	return buildDiffView(rec1, rec2), nil
}

// buildDiffView produces a structured DiffView from two contract records.
func buildDiffView(a, b *ContractRecord) DiffView {
	view := DiffView{
		ID1:     a.ID,
		ID2:     b.ID,
		Lines:   []DiffLine{},
		Summary: "",
	}

	// Compare input hash
	dt := DiffTypeUnchanged
	if a.InputHash != b.InputHash {
		dt = DiffTypeModified
	}
	view.Lines = append(view.Lines, DiffLine{
		LineNumber: 1,
		Left:       a.InputHash,
		Right:      b.InputHash,
		DiffType:   dt,
	})

	// Compare output hash
	dt = DiffTypeUnchanged
	if a.OutputHash != b.OutputHash {
		dt = DiffTypeModified
	}
	view.Lines = append(view.Lines, DiffLine{
		LineNumber: 2,
		Left:       a.OutputHash,
		Right:      b.OutputHash,
		DiffType:   dt,
	})

	// Compare summary
	dt = DiffTypeUnchanged
	if a.Summary != b.Summary {
		if a.Summary == "" {
			dt = DiffTypeAdded
		} else if b.Summary == "" {
			dt = DiffTypeDeleted
		} else {
			dt = DiffTypeModified
		}
	}
	view.Lines = append(view.Lines, DiffLine{
		LineNumber: 3,
		Left:       a.Summary,
		Right:      b.Summary,
		DiffType:   dt,
	})

	// Compare created_at
	dt = DiffTypeUnchanged
	if !a.CreatedAt.Equal(b.CreatedAt) {
		dt = DiffTypeModified
	}
	view.Lines = append(view.Lines, DiffLine{
		LineNumber: 4,
		Left:       a.CreatedAt.Format(time.RFC3339),
		Right:      b.CreatedAt.Format(time.RFC3339),
		DiffType:   dt,
	})

	stats := GetChangeStatistics(view)
	view.Summary = fmt.Sprintf("新增 %d / 删除 %d / 修改 %d / 不变 %d (变更率 %.1f%%)",
		stats.Added, stats.Deleted, stats.Modified, stats.Unchanged, stats.ChangedPct)

	return view
}

// GetChangeStatistics calculates statistics for a DiffView.
func GetChangeStatistics(diff DiffView) ChangeStats {
	var stats ChangeStats
	stats.TotalFields = len(diff.Lines)

	for _, line := range diff.Lines {
		switch line.DiffType {
		case DiffTypeAdded:
			stats.Added++
		case DiffTypeDeleted:
			stats.Deleted++
		case DiffTypeModified:
			stats.Modified++
		case DiffTypeUnchanged:
			stats.Unchanged++
		}
	}

	changed := stats.Added + stats.Deleted + stats.Modified
	if stats.TotalFields > 0 {
		stats.ChangedPct = float64(changed) / float64(stats.TotalFields) * 100
	}

	return stats
}

// GenerateDiffHTML generates an HTML report for a DiffView.
func GenerateDiffHTML(view DiffView) (string, error) {
	var sb strings.Builder

	sb.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<title>契约版本差异报告</title>
<style>
body { font-family: "Microsoft YaHei", "Segoe UI", Arial, sans-serif; margin: 20px; background: #f5f5f5; }
.container { max-width: 1200px; margin: 0 auto; background: #fff; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); }
.header { background: #2c3e50; color: #fff; padding: 20px; border-radius: 8px 8px 0 0; }
.header h1 { margin: 0 0 8px 0; font-size: 20px; }
.header p { margin: 0; opacity: 0.8; font-size: 14px; }
.stats { display: flex; gap: 16px; padding: 16px 20px; background: #ecf0f1; flex-wrap: wrap; }
.stat { background: #fff; padding: 10px 16px; border-radius: 6px; text-align: center; min-width: 80px; }
.stat .num { font-size: 22px; font-weight: bold; }
.stat .label { font-size: 12px; color: #666; }
.stat.added .num { color: #27ae60; }
.stat.deleted .num { color: #c0392b; }
.stat.modified .num { color: #e67e22; }
.stat.unchanged .num { color: #7f8c8d; }
table { width: 100%; border-collapse: collapse; }
th { background: #34495e; color: #fff; padding: 12px 16px; text-align: left; font-size: 13px; }
td { padding: 10px 16px; border-bottom: 1px solid #eee; font-size: 13px; vertical-align: top; }
tr:hover { background: #f8f9fa; }
.ln { color: #999; font-size: 12px; width: 40px; text-align: right; padding-right: 12px; }
.added { background: #d4edda; }
.deleted { background: #f8d7da; }
.modified { background: #fff3cd; }
.unchanged { background: #fff; }
.left-cell, .right-cell { font-family: "Consolas", "Courier New", monospace; word-break: break-all; }
.footer { padding: 12px 20px; color: #999; font-size: 12px; text-align: center; border-top: 1px solid #eee; }
</style>
</head>
<body>
<div class="container">
<div class="header">
<h1>契约版本差异报告</h1>
<p>版本 A: ` + escapeHTML(view.ID1) + ` &nbsp;|&nbsp; 版本 B: ` + escapeHTML(view.ID2) + `</p>
</div>
`)
	sb.WriteString(fmt.Sprintf(`<div class="stats">
<div class="stat added"><div class="num">%d</div><div class="label">新增</div></div>
<div class="stat deleted"><div class="num">%d</div><div class="label">删除</div></div>
<div class="stat modified"><div class="num">%d</div><div class="label">修改</div></div>
<div class="stat unchanged"><div class="num">%d</div><div class="label">不变</div></div>
</div>
`, GetChangeStatistics(view).Added, GetChangeStatistics(view).Deleted, GetChangeStatistics(view).Modified, GetChangeStatistics(view).Unchanged))

	sb.WriteString(`
<table>
<thead>
<tr><th class="ln">#</th><th>字段</th><th>版本 A</th><th>版本 B</th></tr>
</thead>
<tbody>
`)

	fieldLabels := []string{"输入Hash", "输出Hash", "摘要", "创建时间"}
	for i, line := range view.Lines {
		class := string(line.DiffType)
		label := ""
		if i < len(fieldLabels) {
			label = fieldLabels[i]
		} else {
			label = fmt.Sprintf("字段%d", i+1)
		}
		left := escapeHTML(line.Left)
		right := escapeHTML(line.Right)
		if line.DiffType == DiffTypeUnchanged {
			left = "<span style='color:#999'>—</span>"
			right = "<span style='color:#999'>—</span>"
		}
		sb.WriteString(fmt.Sprintf(`<tr class="%s">
<td class="ln">%d</td>
<td class="field-label">%s</td>
<td class="left-cell">%s</td>
<td class="right-cell">%s</td>
</tr>
`, class, line.LineNumber, escapeHTML(label), left, right))
	}

	sb.WriteString(`</tbody>
</table>
<div class="footer">
<p>` + escapeHTML(view.Summary) + ` &nbsp;|&nbsp; 生成时间: ` + escapeHTML(time.Now().Format("2006-01-02 15:04:05")) + `</p>
</div>
</div>
</body>
</html>`)

	return sb.String(), nil
}

// escapeHTML escapes special HTML characters.
func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

// ExportDiffReport exports a DiffView to an HTML file.
func ExportDiffReport(view DiffView, outputPath string) error {
	html, err := GenerateDiffHTML(view)
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, []byte(html), 0o644)
}

// SortRecords sorts a slice of ContractRecord by CreatedAt ascending.
func SortRecords(recs []*ContractRecord) {
	sort.Sort(byCreatedAt(recs))
}

type byCreatedAt []*ContractRecord

func (b byCreatedAt) Len() int           { return len(b) }
func (b byCreatedAt) Less(i, j int) bool { return b[i].CreatedAt.Before(b[j].CreatedAt) }
func (b byCreatedAt) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }