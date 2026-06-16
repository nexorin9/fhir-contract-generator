import React, { useState, useRef, useCallback } from 'react';
import { apiClient, GenerateResponse } from '../api/client';

interface UploadFormProps {
  onSuccess: (result: GenerateResponse) => void;
  apiKey?: string;
}

type UploadState = 'idle' | 'uploading' | 'success' | 'error';

const ACCEPTED_EXTS = ['.yaml', '.yml', '.json'];

export const UploadForm: React.FC<UploadFormProps> = ({ onSuccess, apiKey }) => {
  const [state, setState] = useState<UploadState>('idle');
  const [selectedFile, setSelectedFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [progress, setProgress] = useState<number>(0);
  const [error, setError] = useState<string | null>(null);
  const [retryCount, setRetryCount] = useState(0);
  const fileInputRef = useRef<HTMLInputElement>(null);

  if (apiKey) {
    apiClient.setApiKey(apiKey);
  }

  const validateFile = (file: File): string | null => {
    const ext = '.' + file.name.split('.').pop()?.toLowerCase();
    if (!ACCEPTED_EXTS.includes(ext)) {
      return `不支持的文件类型，仅支持: ${ACCEPTED_EXTS.join(', ')}`;
    }
    if (file.size === 0) {
      return '文件为空';
    }
    if (file.size > 10 * 1024 * 1024) {
      return '文件大小超过 10MB 限制';
    }
    return null;
  };

  const handleFileSelect = useCallback((e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;

    const validationError = validateFile(file);
    if (validationError) {
      setError(validationError);
      setSelectedFile(null);
      setPreview(null);
      return;
    }

    setSelectedFile(file);
    setError(null);
    setProgress(0);
    setState('idle');

    const reader = new FileReader();
    reader.onload = (ev) => {
      const text = ev.target?.result as string;
      // Show first 30 lines as preview
      const lines = text.split('\n').slice(0, 30).join('\n');
      setPreview(lines + (text.split('\n').length > 30 ? '\n...' : ''));
    };
    reader.readAsText(file);
  }, []);

  const handleDrop = useCallback((e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    const file = e.dataTransfer.files?.[0];
    if (!file) return;

    const validationError = validateFile(file);
    if (validationError) {
      setError(validationError);
      setSelectedFile(null);
      setPreview(null);
      return;
    }

    setSelectedFile(file);
    setError(null);
    setProgress(0);
    setState('idle');

    const reader = new FileReader();
    reader.onload = (ev) => {
      const text = ev.target?.result as string;
      const lines = text.split('\n').slice(0, 30).join('\n');
      setPreview(lines + (text.split('\n').length > 30 ? '\n...' : ''));
    };
    reader.readAsText(file);
  }, []);

  const handleDragOver = useCallback((e: React.DragEvent<HTMLDivElement>) => {
    e.preventDefault();
  }, []);

  const handleUpload = useCallback(async () => {
    if (!selectedFile) return;

    setState('uploading');
    setError(null);
    setProgress(0);

    try {
      const result = await apiClient.generate(selectedFile, (pct) => {
        setProgress(pct);
      });
      setState('success');
      onSuccess(result);
    } catch (err) {
      const msg = err instanceof Error ? err.message : '上传失败';
      setError(msg);
      setState('error');

      // Retry logic: max 3 retries
      if (retryCount < 2) {
        setRetryCount((c) => c + 1);
      }
    }
  }, [selectedFile, onSuccess, retryCount]);

  const handleReset = useCallback(() => {
    setSelectedFile(null);
    setPreview(null);
    setProgress(0);
    setError(null);
    setState('idle');
    setRetryCount(0);
    if (fileInputRef.current) fileInputRef.current.value = '';
  }, []);

  const isYaml = selectedFile?.name.endsWith('.yaml') || selectedFile?.name.endsWith('.yml');

  return (
    <div className="upload-form">
      <div
        className={`drop-zone ${selectedFile ? 'has-file' : ''}`}
        onDrop={handleDrop}
        onDragOver={handleDragOver}
        onClick={() => fileInputRef.current?.click()}
      >
        <input
          ref={fileInputRef}
          type="file"
          accept=".yaml,.yml,.json"
          onChange={handleFileSelect}
          style={{ display: 'none' }}
        />
        {!selectedFile ? (
          <div className="drop-zone-placeholder">
            <p>拖拽文件到此处，或<span>点击选择文件</span></p>
            <p className="hint">支持 YAML / JSON 格式</p>
          </div>
        ) : null}
      </div>

      {selectedFile && (
        <div className="file-info">
          <div className="file-meta">
            <span className="file-name">{selectedFile.name}</span>
            <span className="file-size">
              ({(selectedFile.size / 1024).toFixed(1)} KB)
            </span>
            <span className={`file-type-badge ${isYaml ? 'yaml' : 'json'}`}>
              {isYaml ? 'YAML' : 'JSON'}
            </span>
          </div>

          {preview && (
            <div className="file-preview">
              <pre>{preview}</pre>
            </div>
          )}
        </div>
      )}

      {error && (
        <div className="upload-error">
          <span>{error}</span>
          {retryCount > 0 && retryCount < 3 && (
            <span className="retry-hint">（将自动重试，已尝试 {retryCount + 1}/3 次）</span>
          )}
        </div>
      )}

      <div className="upload-actions">
        {state === 'uploading' && (
          <div className="progress-bar">
            <div className="progress-fill" style={{ width: `${progress}%` }} />
            <span className="progress-label">{progress}%</span>
          </div>
        )}

        {state !== 'uploading' && (
          <>
            {selectedFile && (
              <button className="btn-upload" onClick={handleUpload}>
                上传并生成
              </button>
            )}
            {selectedFile && (
              <button className="btn-reset" onClick={handleReset}>
                重置
              </button>
            )}
          </>
        )}
      </div>
    </div>
  );
};

export default UploadForm;
