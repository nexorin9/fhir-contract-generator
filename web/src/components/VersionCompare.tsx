import React, { useState, useEffect } from 'react';
import { apiClient } from '../api/client';

interface DiffLine {
  lineNumber: number;
  left: string;
  right: string;
  diffType: 'added' | 'removed' | 'modified' | 'unchanged';
}

interface ChangeStats {
  added: number;
  removed: number;
  modified: number;
  unchanged: number;
}

interface VersionCompareProps {
  leftId: string;
  rightId: string;
  onBack?: () => void;
}

interface ContractSummary {
  total_fields: number;
  mapped_fields: number;
  unmapped_fields: number;
  duration_ms: number;
}

const summaryToFields = (s: ContractSummary): Record<string, string> => ({
  总字段数: String(s.total_fields),
  已映射字段数: String(s.mapped_fields),
  未映射字段数: String(s.unmapped_fields),
  处理耗时ms: String(s.duration_ms),
});

const buildDiffLines = (
  left: Record<string, string>,
  right: Record<string, string>
): DiffLine[] => {
  const allKeys = Array.from(new Set([...Object.keys(left), ...Object.keys(right)]));
  const lines: DiffLine[] = [];
  let lineNum = 1;

  for (const key of allKeys) {
    const lval = left[key];
    const rval = right[key];

    if (lval === undefined && rval !== undefined) {
      lines.push({ lineNumber: lineNum++, left: '', right: `${key}: ${rval}`, diffType: 'added' });
    } else if (lval !== undefined && rval === undefined) {
      lines.push({ lineNumber: lineNum++, left: `${key}: ${lval}`, right: '', diffType: 'removed' });
    } else if (lval !== rval) {
      lines.push({ lineNumber: lineNum++, left: `${key}: ${lval}`, right: `${key}: ${rval}`, diffType: 'modified' });
    } else {
      lines.push({ lineNumber: lineNum++, left: `${key}: ${lval}`, right: `${key}: ${rval}`, diffType: 'unchanged' });
    }
  }
  return lines;
};

const calcStats = (lines: DiffLine[]): ChangeStats => ({
  added: lines.filter((l) => l.diffType === 'added').length,
  removed: lines.filter((l) => l.diffType === 'removed').length,
  modified: lines.filter((l) => l.diffType === 'modified').length,
  unchanged: lines.filter((l) => l.diffType === 'unchanged').length,
});

export const VersionCompare: React.FC<VersionCompareProps> = ({
  leftId,
  rightId,
  onBack,
}) => {
  const [diffLines, setDiffLines] = useState<DiffLine[]>([]);
  const [stats, setStats] = useState<ChangeStats>({ added: 0, removed: 0, modified: 0, unchanged: 0 });
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [leftMeta, setLeftMeta] = useState({ id: leftId, date: '' });
  const [rightMeta, setRightMeta] = useState({ id: rightId, date: '' });

  useEffect(() => {
    if (!leftId || !rightId) return;

    const load = async () => {
      setLoading(true);
      setError(null);
      try {
        const [leftRec, rightRec] = await Promise.all([
          apiClient.getContract(leftId),
          apiClient.getContract(rightId),
        ]);

        const lFields = summaryToFields(leftRec.summary);
        const rFields = summaryToFields(rightRec.summary);

        setLeftMeta({ id: leftId, date: `${leftRec.summary.total_fields} 条字段` });
        setRightMeta({ id: rightId, date: `${rightRec.summary.total_fields} 条字段` });

        const lines = buildDiffLines(lFields, rFields);
        setDiffLines(lines);
        setStats(calcStats(lines));
      } catch (err) {
        setError(err instanceof Error ? err.message : '加载比对数据失败');
      } finally {
        setLoading(false);
      }
    };

    load();
  }, [leftId, rightId]);

  const exportHTML = () => {
    const html = `<!DOCTYPE html>
<html><head><meta charset="utf-8"><title>版本比对 ${leftId} vs ${rightId}</title>
<style>
body{font-family:monospace;margin:20px;}
table{border-collapse:collapse;width:100%}
th,td{border:1px solid #ccc;padding:6px 10px}
.added{background:#e6ffed}
.removed{background:#ffeef0}
.modified{background:#fff9c4}
.unchanged{background:#fafafa}
.summary{margin:12px 0;padding:10px;background:#f5f5f5}
</style></head>
<body>
<h2>版本比对: ${leftId} → ${rightId}</h2>
<div class="summary">
<strong>新增:</strong> ${stats.added} &nbsp;
<strong>删除:</strong> ${stats.removed} &nbsp;
<strong>修改:</strong> ${stats.modified} &nbsp;
<strong>未变:</strong> ${stats.unchanged}
</div>
<table>
<tr><th>#</th><th>左侧</th><th>右侧</th></tr>
${diffLines
  .map(
    (l) =>
      `<tr class="${l.diffType}"><td>${l.lineNumber}</td><td>${l.left}</td><td>${l.right}</td></tr>`
  )
  .join('\n')}
</table></body></html>`;

    const blob = new Blob([html], { type: 'text/html' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `diff_${leftId}_${rightId}.html`;
    a.click();
    URL.revokeObjectURL(url);
  };

  if (loading) return <div className="compare-loading">加载比对数据...</div>;
  if (error) return <div className="compare-error">{error}</div>;

  return (
    <div className="version-compare">
      <div className="compare-header">
        <div className="compare-title">
          <span className="version-badge">v1</span>
          <span className="version-id">{leftMeta.id}</span>
          <span className="compare-arrow">⟷</span>
          <span className="version-badge">v2</span>
          <span className="version-id">{rightMeta.id}</span>
        </div>
        <div className="compare-actions">
          <button className="btn-export" onClick={exportHTML}>
            导出差异报告
          </button>
          {onBack && (
            <button className="btn-back" onClick={onBack}>
              返回
            </button>
          )}
        </div>
      </div>

      <div className="change-stats">
        <span className="stat added">+ 新增 {stats.added}</span>
        <span className="stat removed">- 删除 {stats.removed}</span>
        <span className="stat modified">~ 修改 {stats.modified}</span>
        <span className="stat unchanged">未变 {stats.unchanged}</span>
      </div>

      <div className="diff-table-wrapper">
        <table className="diff-table">
          <thead>
            <tr>
              <th className="col-line-num">#</th>
              <th className="col-left">版本 {leftMeta.id}</th>
              <th className="col-right">版本 {rightMeta.id}</th>
            </tr>
          </thead>
          <tbody>
            {diffLines.map((line) => (
              <tr
                key={line.lineNumber}
                className={`diff-row diff-${line.diffType}`}
              >
                <td className="col-line-num">{line.lineNumber}</td>
                <td className="col-left">{line.left || <span className="empty-cell">-</span>}</td>
                <td className="col-right">{line.right || <span className="empty-cell">-</span>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default VersionCompare;