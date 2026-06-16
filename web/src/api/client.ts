// API client for FHIR Contract Generator backend

export interface GenerateRequest {
  file: File;
}

export interface GenerateResponse {
  id: string;
  summary: {
    total_fields: number;
    mapped_fields: number;
    unmapped_fields: number;
    duration_ms: number;
  };
  contract_md?: string;
  contract_schema_json?: string;
}

export interface ContractRecord {
  id: string;
  input_hash: string;
  output_hash: string;
  created_at: string;
  summary: string;
}

export interface ContractListResponse {
  contracts: ContractRecord[];
  total: number;
}

export interface ErrorResponse {
  error: string;
  detail?: string;
}

const API_BASE = '/api';

export class ApiClient {
  private baseUrl: string;
  private apiKey: string | null = null;

  constructor(baseUrl: string = API_BASE) {
    this.baseUrl = baseUrl;
    this.apiKey = localStorage.getItem('api_key');
  }

  setApiKey(key: string) {
    this.apiKey = key;
    localStorage.setItem('api_key', key);
  }

  private headers(): HeadersInit {
    const headers: HeadersInit = {};
    if (this.apiKey) {
      headers['X-API-Key'] = this.apiKey;
    }
    return headers;
  }

  async health(): Promise<{ status: string }> {
    const res = await fetch(`${this.baseUrl}/health`, {
      headers: this.headers(),
    });
    if (!res.ok) throw new Error(`Health check failed: ${res.status}`);
    return res.json();
  }

  async generate(
    file: File,
    onProgress?: (pct: number) => void
  ): Promise<GenerateResponse> {
    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();

      xhr.upload.addEventListener('progress', (e) => {
        if (e.lengthComputable && onProgress) {
          onProgress(Math.round((e.loaded / e.total) * 100));
        }
      });

      xhr.addEventListener('load', () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          try {
            resolve(JSON.parse(xhr.responseText));
          } catch {
            reject(new Error('Invalid JSON response'));
          }
        } else if (xhr.status === 401 || xhr.status === 403) {
          reject(new Error('API Key 无效或缺失'));
        } else {
          try {
            const err: ErrorResponse = JSON.parse(xhr.responseText);
            reject(new Error(err.error || `请求失败: ${xhr.status}`));
          } catch {
            reject(new Error(`请求失败: ${xhr.status}`));
          }
        }
      });

      xhr.addEventListener('error', () => reject(new Error('网络错误')));
      xhr.addEventListener('abort', () => reject(new Error('请求已取消')));

      const formData = new FormData();
      formData.append('file', file);

      xhr.open('POST', `${this.baseUrl}/generate`);
      if (this.apiKey) xhr.setRequestHeader('X-API-Key', this.apiKey);
      xhr.send(formData);
    });
  }

  async listContracts(limit = 20, offset = 0): Promise<ContractListResponse> {
    const res = await fetch(
      `${this.baseUrl}/contracts?limit=${limit}&offset=${offset}`,
      { headers: this.headers() }
    );
    if (!res.ok) throw new Error(`获取历史失败: ${res.status}`);
    return res.json();
  }

  async getContract(id: string): Promise<GenerateResponse> {
    const res = await fetch(`${this.baseUrl}/contracts/${id}`, {
      headers: this.headers(),
    });
    if (!res.ok) throw new Error(`获取契约详情失败: ${res.status}`);
    return res.json();
  }
}

export const apiClient = new ApiClient();
