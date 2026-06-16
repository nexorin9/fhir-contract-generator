import React from 'react';
import { useParams } from 'react-router-dom';

const ResultPage: React.FC = () => {
  const { id } = useParams<{ id: string }>();
  return (
    <div>
      <h2>映射结果</h2>
      <p>契约 ID: {id}</p>
    </div>
  );
};

export default ResultPage;