import React from 'react';
import { useSearchParams, useNavigate } from 'react-router-dom';
import { VersionCompare } from '../components/VersionCompare';

const ComparePage: React.FC = () => {
  const [searchParams] = useSearchParams();
  const navigate = useNavigate();

  const leftId = searchParams.get('left') ?? '';
  const rightId = searchParams.get('right') ?? '';

  return (
    <div className="page-compare">
      <div className="page-header">
        <h2>版本比对</h2>
      </div>
      {leftId && rightId ? (
        <VersionCompare
          leftId={leftId}
          rightId={rightId}
          onBack={() => navigate('/history')}
        />
      ) : (
        <div className="compare-empty">
          <p>请从历史版本列表选择两个版本进行比对。</p>
          <button className="btn-goto-history" onClick={() => navigate('/history')}>
            前往历史版本
          </button>
        </div>
      )}
    </div>
  );
};

export default ComparePage;