import React from 'react';
import { useNavigate } from 'react-router-dom';
import { ContractHistory } from '../components/ContractHistory';

const HistoryPage: React.FC = () => {
  const navigate = useNavigate();

  const handleSelectContract = (id: string) => {
    navigate(`/result/${id}`);
  };

  const handleCompare = (_id1: string, _id2: string) => {
    // placeholder — actual compare flow via ComparePage
  };

  return (
    <div className="page-history">
      <div className="page-header">
        <h2>历史版本</h2>
      </div>
      <ContractHistory
        onSelectContract={handleSelectContract}
        onCompare={handleCompare}
      />
    </div>
  );
};

export default HistoryPage;