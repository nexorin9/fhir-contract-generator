import React from 'react';

export type ConfidenceLevel = 'HIGH' | 'MEDIUM' | 'LOW' | 'NONE';

interface ConfidenceBadgeProps {
  level: ConfidenceLevel;
  showLabel?: boolean;
}

const BADGE_CLASS: Record<ConfidenceLevel, string> = {
  HIGH: 'badge-high',
  MEDIUM: 'badge-medium',
  LOW: 'badge-low',
  NONE: 'badge-none',
};

const BADGE_LABEL: Record<ConfidenceLevel, string> = {
  HIGH: '高',
  MEDIUM: '中',
  LOW: '低',
  NONE: '无',
};

export const ConfidenceBadge: React.FC<ConfidenceBadgeProps> = ({
  level,
  showLabel = true,
}) => {
  return (
    <span className={`confidence-badge ${BADGE_CLASS[level]}`}>
      {showLabel ? BADGE_LABEL[level] : level}
    </span>
  );
};

export default ConfidenceBadge;