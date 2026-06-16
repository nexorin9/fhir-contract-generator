import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { UploadForm } from './UploadForm';
import { apiClient } from '../api/client';

const fakeFile = (name: string, content: string, size?: number) => {
  const blob = new Blob([content], { type: 'application/json' });
  Object.defineProperty(blob, 'name', { value: name });
  Object.defineProperty(blob, 'size', { value: size ?? content.length });
  return blob as unknown as File;
};

vi.mock('../api/client', () => ({
  apiClient: {
    setApiKey: vi.fn(),
    generate: vi.fn(),
  },
}));

describe('UploadForm', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('renders idle state with drop zone', () => {
    const { container } = render(<UploadForm onSuccess={vi.fn()} />);
    expect(container.querySelector('.drop-zone')).toBeTruthy();
    expect(screen.getByText(/拖拽文件到此处/)).toBeTruthy();
  });

  it('accepts a valid JSON file and shows filename', async () => {
    const file = fakeFile('test.json', '{"fields": []}', 15);
    const { container } = render(<UploadForm onSuccess={vi.fn()} />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [file] } });
    await waitFor(() => {
      expect(screen.getByText('test.json')).toBeTruthy();
    });
  });

  it('rejects files with unsupported extension', async () => {
    const file = fakeFile('test.csv', 'a,b\n1,2', 10);
    const { container } = render(<UploadForm onSuccess={vi.fn()} />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [file] } });
    await waitFor(() => {
      expect(screen.getByText(/不支持的文件类型/)).toBeTruthy();
    });
  });

  it('rejects empty file', async () => {
    const file = fakeFile('empty.json', '', 0);
    const { container } = render(<UploadForm onSuccess={vi.fn()} />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [file] } });
    await waitFor(() => {
      expect(screen.getByText(/文件为空/)).toBeTruthy();
    });
  });

  it('calls onSuccess after successful upload', async () => {
    const file = fakeFile('lis.yaml', 'fields: []', 12);
    const mockResult = {
      id: 'c1',
      summary: { total_fields: 5, mapped_fields: 4, unmapped_fields: 1, duration_ms: 320 },
    };
    vi.mocked(apiClient.generate).mockResolvedValue(mockResult);

    const onSuccess = vi.fn();
    const { container } = render(<UploadForm onSuccess={onSuccess} />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [file] } });

    const btn = screen.getByText('上传并生成');
    fireEvent.click(btn);

    await waitFor(() => {
      expect(onSuccess).toHaveBeenCalledWith(mockResult);
    });
  });

  it('shows error message on upload failure', async () => {
    const file = fakeFile('lis.yaml', 'fields: []', 12);
    vi.mocked(apiClient.generate).mockRejectedValue(new Error('网络错误'));

    const onSuccess = vi.fn();
    const { container } = render(<UploadForm onSuccess={onSuccess} />);
    const input = container.querySelector('input[type="file"]') as HTMLInputElement;
    fireEvent.change(input, { target: { files: [file] } });

    const btn = screen.getByText('上传并生成');
    fireEvent.click(btn);

    await waitFor(() => {
      expect(screen.getByText(/网络错误/)).toBeTruthy();
    });
  });
});
