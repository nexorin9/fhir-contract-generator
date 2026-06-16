import React, { useState } from 'react';
import ReactMarkdown from 'react-markdown';
import { ConfidenceBadge, ConfidenceLevel } from './ConfidenceBadge';

export interface FieldMapping {
  source_field: string;
  target_resource: string;
  target_field: string;
  confidence: ConfidenceLevel;
  validation_rule?: string;
}

export interface MappingResultData {
  mappings: FieldMapping[];
  unmapped: { field: string; reason: string }[];
  summary: {
    total: number;
    mapped: number;
    high_confidence: number;
    medium_confidence: number;
    low_confidence: number;
    duration_ms: number;
  };
  contract_md?: string;
  contract_schema_json?: string;
}

type ViewMode = 'markdown' | 'schema' | 'html';

interface MappingResultProps {
  data: MappingResultData;
  onPrint?: () => void;
}

const SchemaTreeView: React.FC<{ schema: string }> = ({ schema }) => {
  let parsed: unknown;
  try {
    parsed = JSON.parse(schema);
  } catch {
    return <pre className="schema-parse-error">JSON Schema 解析失败</pre>;
  }

  const renderValue = (value: unknown, indent = 0): React.ReactNode => {
    if (value === null || value === undefined) {
      return <span className="schema-null">null</span>;
    }
    if (typeof value === 'boolean') {
      return <span className="schema-boolean">{String(value)}</span>;
    }
    if (typeof value === 'number') {
      return <span className="schema-number">{value}</span>;
    }
    if (typeof value === 'string') {
      return <span className="schema-string">"{value}"</span>;
    }
    if (Array.isArray(value)) {
      if (value.length === 0) return <span className="schema-array">[]</span>;
      return (
        <ul className="schema-array">
          {value.map((item, i) => (
            <li key={i}>
              {renderValue(item, indent + 1)}
            </li>
          ))}
        </ul>
      );
    }
    if (typeof value === 'object') {
      return (
        <ul className="schema-object">
          {Object.entries(value as Record<string, unknown>).map(([k, v]) => (
            <li key={k}>
              <span className="schema-key">{k}</span>: {renderValue(v, indent + 1)}
            </li>
          ))}
        </ul>
      );
    }
    return <span>{String(value)}</span>;
  };

  return <div className="schema-tree">{renderValue(parsed)}</div>;
};

export const MappingResult: React.FC<MappingResultProps> = ({ data, onPrint }) => {
  const [view, setView] = useState<ViewMode>('markdown');
  const [showUnmapped, setShowUnmapped] = useState(false);

  const { mappings, unmapped, summary, contract_md, contract_schema_json } = data;

  return (
    <div className="mapping-result">
      <div className="result-summary">
        <div className="summary-stat">
          <span className="stat-label">总字段</span>
          <span className="stat-value">{summary.total}</span>
        </div>
        <div className="summary-stat">
          <span className="stat-label">已映射</span>
          <span className="stat-value">{summary.mapped}</span>
        </div>
        <div className="summary-stat high">
          <span className="stat-label">高置信</span>
          <span className="stat-value">{summary.high_confidence}</span>
        </div>
        <div className="summary-stat medium">
          <span className="stat-label">中置信</span>
          <span className="stat-value">{summary.medium_confidence}</span>
        </div>
        <div className="summary-stat low">
          <span className="stat-label">低置信</span>
          <span className="stat-value">{summary.low_confidence}</span>
        </div>
        <div className="summary-stat">
          <span className="stat-label">耗时</span>
          <span className="stat-value">{summary.duration_ms}ms</span>
        </div>
      </div>

      <div className="view-tabs">
        <button
          className={`tab-btn ${view === 'markdown' ? 'active' : ''}`}
          onClick={() => setView('markdown')}
        >
          Markdown
        </button>
        <button
          className={`tab-btn ${view === 'schema' ? 'active' : ''}`}
          onClick={() => setView('schema')}
        >
          JSON Schema
        </button>
        <button
          className={`tab-btn ${view === 'html' ? 'active' : ''}`}
          onClick={() => setView('html')}
        >
          打印视图
        </button>
      </div>

      <div className="view-content">
        {view === 'markdown' && (
          <div className="markdown-view">
            {contract_md ? (
              <ReactMarkdown>{contract_md}</ReactMarkdown>
            ) : (
              <table className="mapping-table">
                <thead>
                  <tr>
                    <th>源字段</th>
                    <th>目标资源</th>
                    <th>目标字段</th>
                    <th>置信度</th>
                  </tr>
                </thead>
                <tbody>
                  {mappings.map((m, i) => (
                    <tr key={i}>
                      <td className="field-source">{m.source_field}</td>
                      <td className="field-target-resource">{m.target_resource}</td>
                      <td className="field-target-field">{m.target_field}</td>
                      <td className="field-confidence">
                        <ConfidenceBadge level={m.confidence} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            )}
          </div>
        )}

        {view === 'schema' && (
          <div className="schema-view">
            {contract_schema_json ? (
              <SchemaTreeView schema={contract_schema_json} />
            ) : (
              <pre className="schema-empty">无 JSON Schema 数据</pre>
            )}
          </div>
        )}

        {view === 'html' && (
          <div className="html-view print-container">
            <div className="print-header">
              <span className="hospital-name">[ 医院名称 ]</span>
              <span className="report-date">{new Date().toLocaleDateString('zh-CN')}</span>
            </div>
            <table className="mapping-table print-table">
              <thead>
                <tr>
                  <th>源字段</th>
                  <th>目标资源</th>
                  <th>目标字段</th>
                  <th>置信度</th>
                </tr>
              </thead>
              <tbody>
                {mappings.map((m, i) => (
                  <tr key={i}>
                    <td>{m.source_field}</td>
                    <td>{m.target_resource}</td>
                    <td>{m.target_field}</td>
                    <td><ConfidenceBadge level={m.confidence} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
            <div className="print-footer">
              <span>第 1 页</span>
            </div>
          </div>
        )}
      </div>

      {unmapped.length > 0 && (
        <div className="unmapped-section">
          <button
            className="unmapped-toggle"
            onClick={() => setShowUnmapped((v) => !v)}
          >
            {showUnmapped ? '▼' : '▶'} 未映射字段 ({unmapped.length})
          </button>
          {showUnmapped && (
            <table className="unmapped-table">
              <thead>
                <tr>
                  <th>字段</th>
                  <th>原因</th>
                </tr>
              </thead>
              <tbody>
                {unmapped.map((u, i) => (
                  <tr key={i}>
                    <td className="unmapped-field">{u.field}</td>
                    <td className="unmapped-reason">{u.reason}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}

      {onPrint && (
        <div className="result-actions">
          <button className="btn-print" onClick={onPrint}>
            打印契约文档
          </button>
        </div>
      )}
    </div>
  );
};

export default MappingResult;