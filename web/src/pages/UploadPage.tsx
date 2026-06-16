import React, { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import UploadForm from '../components/UploadForm';
import type { GenerateResponse } from '../api/client';

const UploadPage: React.FC = () => {
  const navigate = useNavigate();
  const [apiKey] = useState(() => localStorage.getItem('api_key') ?? '');

  const handleSuccess = (result: GenerateResponse) => {
    navigate(`/result/${result.id}`);
  };

  return (
    <div className="upload-page">
      <div className="upload-header">
        <h2>上传接口文档</h2>
        <p>上传 LIS/PACS YAML 或 JSON 接口文档，生成 FHIR R4 映射草稿。</p>
      </div>
      <UploadForm onSuccess={handleSuccess} apiKey={apiKey} />
    </div>
  );
};

export default UploadPage;
