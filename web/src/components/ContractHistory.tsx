import React, { useState, useEffect, useCallback } from 'react';
import { apiClient, ContractRecord } from '../api/client';

export type SortKey = 'created_at' | 'field_count';
export type SortDir = 'asc' | 'desc';

interface ContractHistoryProps {
  onSelectContract?: (id: string) => void;
  onCompare?: (id1: string, id2: string) => void;
}

interface FilterState {
  systemType: 'all' | 'LIS' | 'PACS';
  dateFrom: string;
  dateTo: string;
}

const parseFieldCount = (summary: string): number => {
  const match = summary.match(/(\d+)\s*条字段/);
  return match ? parseInt(match[1], 10) : 0;
};

const formatDate = (iso: string): string => {
  try {
    return new Date(iso).toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit',
    });
  } catch {
    return iso;
  }
};

const ContractRow: React.FC<{
  contract: ContractRecord;
  checked: boolean;
  onToggle: (id: string) => void;
  onSelect: (id: string) => void;
  onCompare: (id: string) => void;
}> = ({ contract, checked, onToggle, onSelect, onCompare }) => {
  const fieldCount = parseFieldCount(contract.summary);

  return (
    <tr className={`contract-row ${checked ? 'row-selected' : ''}`}>
      <td className="col-check">
        <input
          type="checkbox"
          checked={checked}
          onChange={() => onToggle(contract.id)}
          aria-label={`选择版本 ${contract.id}`}
        />
      </td>
      <td className="col-id">{contract.id}</td>
      <td className="col-date">{formatDate(contract.created_at)}</td>
      <td className="col-fields">{fieldCount > 0 ? `${fieldCount} 条` : '-'}</td>
      <td className="col-summary">{contract.summary || '-'}</td>
      <td className="col-actions">
        <button
          className="btn-action btn-view"
          onClick={() => onSelect(contract.id)}
          title="查看详情"
        >
          查看
        </button>
        <button
          className="btn-action btn-compare"
          onClick={() => onCompare(contract.id)}
          title="比对"
        >
          比对
        </button>
      </td>
    </tr>
  );
};

export const ContractHistory: React.FC<ContractHistoryProps> = ({
  onSelectContract,
  onCompare,
}) => {
  const [contracts, setContracts] = useState<ContractRecord[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [sortKey, setSortKey] = useState<SortKey>('created_at');
  const [sortDir, setSortDir] = useState<SortDir>('desc');
  const [filter, setFilter] = useState<FilterState>({
    systemType: 'all',
    dateFrom: '',
    dateTo: '',
  });

  const fetchContracts = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await apiClient.listContracts(100, 0);
      setContracts(data.contracts);
    } catch (err) {
      setError(err instanceof Error ? err.message : '加载历史失败');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchContracts();
  }, [fetchContracts]);

  const toggleSelect = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) {
        next.delete(id);
      } else {
        next.add(id);
      }
      return next;
    });
  };

  const handleSort = (key: SortKey) => {
    if (sortKey === key) {
      setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir('desc');
    }
  };

  const handleFilterChange = (field: keyof FilterState, value: string) => {
    setFilter((prev) => ({ ...prev, [field]: value }));
  };

  const filteredContracts = contracts.filter((c) => {
    if (filter.systemType !== 'all') {
      const sysMatch =
        filter.systemType === 'LIS'
          ? c.summary.toLowerCase().includes('lis')
          : c.summary.toLowerCase().includes('pacs');
      if (!sysMatch) return false;
    }
    if (filter.dateFrom) {
      const d = new Date(c.created_at);
      const from = new Date(filter.dateFrom);
      if (d < from) return false;
    }
    if (filter.dateTo) {
      const d = new Date(c.created_at);
      const to = new Date(filter.dateTo);
      if (d > to) return false;
    }
    return true;
  });

  const sortedContracts = [...filteredContracts].sort((a, b) => {
    let cmp = 0;
    if (sortKey === 'created_at') {
      cmp =
        new Date(a.created_at).getTime() - new Date(b.created_at).getTime();
    } else {
      cmp = parseFieldCount(a.summary) - parseFieldCount(b.summary);
    }
    return sortDir === 'asc' ? cmp : -cmp;
  });

  const handleCompareSelected = () => {
    const ids = Array.from(selected);
    if (ids.length === 2 && onCompare) {
      onCompare(ids[0], ids[1]);
    }
  };

  const sortIndicator = (key: SortKey): string => {
    if (sortKey !== key) return '';
    return sortDir === 'asc' ? ' ↑' : ' ↓';
  };

  return (
    <div className="contract-history">
      <div className="history-toolbar">
        <div className="filter-group">
          <label className="filter-label">
            系统类型
            <select
              value={filter.systemType}
              onChange={(e) =>
                handleFilterChange(
                  'systemType',
                  e.target.value as FilterState['systemType']
                )
              }
              className="filter-select"
            >
              <option value="all">全部</option>
              <option value="LIS">LIS</option>
              <option value="PACS">PACS</option>
            </select>
          </label>
          <label className="filter-label">
            开始日期
            <input
              type="date"
              value={filter.dateFrom}
              onChange={(e) => handleFilterChange('dateFrom', e.target.value)}
              className="filter-input"
            />
          </label>
          <label className="filter-label">
            结束日期
            <input
              type="date"
              value={filter.dateTo}
              onChange={(e) => handleFilterChange('dateTo', e.target.value)}
              className="filter-input"
            />
          </label>
        </div>
        <div className="toolbar-actions">
          <button
            className="btn-compare-selected"
            onClick={handleCompareSelected}
            disabled={selected.size !== 2}
            title={selected.size !== 2 ? '请选择 2 个版本' : '比对选中版本'}
          >
            比对选中 ({selected.size})
          </button>
          <button className="btn-refresh" onClick={fetchContracts}>
            刷新
          </button>
        </div>
      </div>

      {loading && <div className="history-loading">加载中...</div>}
      {error && <div className="history-error">{error}</div>}

      {!loading && !error && (
        <>
          <div className="history-count">
            共 {sortedContracts.length} 条记录
            {selected.size > 0 && `，已选 ${selected.size} 条`}
          </div>
          <table className="history-table">
            <thead>
              <tr>
                <th className="col-check"></th>
                <th className="col-id">版本ID</th>
                <th
                  className="col-date sortable"
                  onClick={() => handleSort('created_at')}
                >
                  创建时间{sortIndicator('created_at')}
                </th>
                <th
                  className="col-fields sortable"
                  onClick={() => handleSort('field_count')}
                >
                  字段数{sortIndicator('field_count')}
                </th>
                <th className="col-summary">摘要</th>
                <th className="col-actions">操作</th>
              </tr>
            </thead>
            <tbody>
              {sortedContracts.length === 0 ? (
                <tr>
                  <td colSpan={6} className="empty-row">
                    暂无数据
                  </td>
                </tr>
              ) : (
                sortedContracts.map((c) => (
                  <ContractRow
                    key={c.id}
                    contract={c}
                    checked={selected.has(c.id)}
                    onToggle={toggleSelect}
                    onSelect={(id) =>
                      onSelectContract ? onSelectContract(id) : null
                    }
                    onCompare={(id) => {
                      if (onCompare) onCompare(id, id);
                    }}
                  />
                ))
              )}
            </tbody>
          </table>
        </>
      )}
    </div>
  );
};

export default ContractHistory;