import { describe, it, expect, vi } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/react';
import { MappingResult, MappingResultData } from './MappingResult';
import { ConfidenceBadge } from './ConfidenceBadge';

const makeData = (overrides: Partial<MappingResultData> = {}): MappingResultData => ({
  mappings: [
    {
      source_field: 'patient_id',
      target_resource: 'Patient',
      target_field: 'id',
      confidence: 'HIGH',
    },
    {
      source_field: 'lab_code',
      target_resource: 'Observation',
      target_field: 'code',
      confidence: 'MEDIUM',
    },
    {
      source_field: 'result_value',
      target_resource: 'Observation',
      target_field: 'value',
      confidence: 'LOW',
    },
  ],
  unmapped: [
    { field: 'unknown_field', reason: 'UNKNOWN_FIELD' },
  ],
  summary: {
    total: 4,
    mapped: 3,
    high_confidence: 1,
    medium_confidence: 1,
    low_confidence: 1,
    duration_ms: 120,
  },
  ...overrides,
});

describe('ConfidenceBadge', () => {
  it('renders HIGH badge', () => {
    render(<ConfidenceBadge level="HIGH" />);
    expect(screen.getByText('高')).toBeTruthy();
  });

  it('renders MEDIUM badge', () => {
    render(<ConfidenceBadge level="MEDIUM" />);
    expect(screen.getByText('中')).toBeTruthy();
  });

  it('renders LOW badge', () => {
    render(<ConfidenceBadge level="LOW" />);
    expect(screen.getByText('低')).toBeTruthy();
  });

  it('renders NONE badge', () => {
    render(<ConfidenceBadge level="NONE" />);
    expect(screen.getByText('无')).toBeTruthy();
  });

  it('renders level code when showLabel is false', () => {
    render(<ConfidenceBadge level="HIGH" showLabel={false} />);
    expect(screen.getByText('HIGH')).toBeTruthy();
  });
});

describe('MappingResult', () => {
  it('renders summary stats', () => {
    const data = makeData();
    render(<MappingResult data={data} />);
    expect(screen.getByText('4')).toBeTruthy(); // total
    expect(screen.getByText('3')).toBeTruthy(); // mapped
    expect(screen.getByText('120ms')).toBeTruthy(); // duration
  });

  it('shows markdown table by default', () => {
    const data = makeData();
    render(<MappingResult data={data} />);
    expect(screen.getByText('patient_id')).toBeTruthy();
    expect(screen.getByText('Patient')).toBeTruthy();
  });

  it('switches to JSON Schema view', () => {
    const data = makeData({ contract_schema_json: '{"type":"object"}' });
    render(<MappingResult data={data} />);
    fireEvent.click(screen.getByText('JSON Schema'));
    expect(screen.getByText('type')).toBeTruthy();
  });

  it('switches to HTML print view', () => {
    const data = makeData();
    render(<MappingResult data={data} />);
    fireEvent.click(screen.getByText('打印视图'));
    expect(screen.getByText('[ 医院名称 ]')).toBeTruthy();
  });

  it('shows unmapped section when collapsed', () => {
    const data = makeData();
    render(<MappingResult data={data} />);
    expect(screen.getByText(/未映射字段/)).toBeTruthy();
  });

  it('expands unmapped section on click', () => {
    const data = makeData();
    render(<MappingResult data={data} />);
    fireEvent.click(screen.getByText(/▶ 未映射字段/));
    expect(screen.getByText('unknown_field')).toBeTruthy();
  });

  it('calls onPrint when print button is clicked', () => {
    const onPrint = vi.fn();
    const data = makeData();
    render(<MappingResult data={data} onPrint={onPrint} />);
    fireEvent.click(screen.getByText('打印契约文档'));
    expect(onPrint).toHaveBeenCalledOnce();
  });
});