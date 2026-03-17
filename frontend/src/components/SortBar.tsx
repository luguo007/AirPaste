/**
 * SortBar — Sort selector for item list
 */

import type { SortBy, SortOrder } from '../types';
import './SortBar.css';

interface SortBarProps {
    sortBy: SortBy;
    sortOrder: SortOrder;
    onChange: (sortBy: SortBy, sortOrder: SortOrder) => void;
}

const SORT_OPTIONS: { value: SortBy; label: string }[] = [
    { value: 'ttl_remaining', label: '剩余时间' },
    { value: 'created_at', label: '创建时间' },
    { value: 'size', label: '大小' },
];

export function SortBar({ sortBy, sortOrder, onChange }: SortBarProps) {
    return (
        <div className="sort-bar">
            <span className="sort-label">排序：</span>
            {SORT_OPTIONS.map((opt) => (
                <button
                    key={opt.value}
                    className={`sort-btn ${sortBy === opt.value ? 'active' : ''}`}
                    onClick={() => onChange(opt.value, sortBy === opt.value ? (sortOrder === 'asc' ? 'desc' : 'asc') : 'asc')}
                >
                    {opt.label}
                    {sortBy === opt.value && (
                        <span className="sort-arrow">{sortOrder === 'asc' ? ' ↑' : ' ↓'}</span>
                    )}
                </button>
            ))}
        </div>
    );
}
