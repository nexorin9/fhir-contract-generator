import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, fireEvent } from '@testing-library/react';
import { ContractHistory } from './ContractHistory';
import { apiClient } from '../api/client';

const mockContracts = [
  {
    id: 'c001',
    input_hash: 'hash1',
    output_hash: 'ohash1',
    created_at: '2026-01-15T10:00:00Z',
    summary: 'LIS 系统，20 条字段，耗时 2100ms',
  },
  {
    id: 'c002',
    input_hash: 'hash2',
    output_hash: 'ohash2',
    created_at: '2026-01-20T14:30:00Z',
    summary: 'PACS 系统，10 条字段，耗时 1500ms',
  },
  {
    id: 'c003',
    input_hash: 'hash3',
    output_hash: 'ohash3',
    created_at: '2026-02-01T09:00:00Z',
    summary: 'LIS 系统，18 条字段，耗时 1900ms',
  },
];

vi.mock('../api/client', () => ({
  apiClient: {
    listContracts: vi.fn(),
  },
}));

describe('ContractHistory', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders loading state initially', () => {
    vi.mocked(apiClient.listContracts).mockImplementation(
      () => new Promise(() => {})
    );
    render(<ContractHistory />);
    expect(screen.getByText('加载中...')).toBeTruthy();
  });

  it('renders contract list after loading', async () => {
    vi.mocked(apiClient.listContracts).mockResolvedValue({
      contracts: mockContracts,
      total: mockContracts.length,
    });
    render(<ContractHistory />);
    await waitFor(() => {
      expect(screen.queryByText('加载中...')).toBeNull();
    });
    expect(screen.getByText('c001')).toBeTruthy();
    expect(screen.getByText('c002')).toBeTruthy();
  });

  it('shows error state on API failure', async () => {
    vi.mocked(apiClient.listContracts).mockRejectedValue(
      new Error('网络错误')
    );
    render(<ContractHistory />);
    await waitFor(() => {
      expect(screen.getByText('网络错误')).toBeTruthy();
    });
  });

  it('filters by system type (LIS)', async () => {
    vi.mocked(apiClient.listContracts).mockResolvedValue({
      contracts: mockContracts,
      total: mockContracts.length,
    });
    render(<ContractHistory />);
    await waitFor(() => screen.getByText('c001'));

    const select = screen.getByRole('combobox');
    fireEvent.change(select, { target: { value: 'LIS' } });

    expect(screen.getByText('c001')).toBeTruthy();
    expect(screen.getByText('c003')).toBeTruthy();
    expect(screen.queryByText('c002')).toBeNull();
  });

  it('filters by system type (PACS)', async () => {
    vi.mocked(apiClient.listContracts).mockResolvedValue({
      contracts: mockContracts,
      total: mockContracts.length,
    });
    render(<ContractHistory />);
    await waitFor(() => screen.getByText('c001'));

    const select = screen.getByRole('combobox');
    fireEvent.change(select, { target: { value: 'PACS' } });

    expect(screen.queryByText('c001')).toBeNull();
    expect(screen.getByText('c002')).toBeTruthy();
  });

  it('shows empty state when no contracts', async () => {
    vi.mocked(apiClient.listContracts).mockResolvedValue({
      contracts: [],
      total: 0,
    });
    render(<ContractHistory />);
    await waitFor(() => {
      expect(screen.getByText('暂无数据')).toBeTruthy();
    });
  });
});