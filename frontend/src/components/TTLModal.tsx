/**
 * TTLModal v1.2 — TTL 调整弹窗
 * 发送 ttl_seconds（API 总表 §7.4），而非 ttl_hours
 */

import { useState } from 'react';
import { updateItemTTL } from '../services/itemService';
import type { ClipboardItem } from '../types';
import './TTLModal.css';

interface TTLModalProps {
    item: ClipboardItem;
    onClose: () => void;
}

const PRESETS = [
    { label: '1 小时',  seconds: 3600 },
    { label: '6 小时',  seconds: 21600 },
    { label: '24 小时', seconds: 86400 },
    { label: '3 天',    seconds: 259200 },
    { label: '7 天',    seconds: 604800 },
    { label: '30 天',   seconds: 2592000 },
];

export function TTLModal({ item, onClose }: TTLModalProps) {
    const [seconds, setSeconds] = useState<string>('86400'); // default 24h
    const [busy, setBusy] = useState(false);

    // expires_at is now Unix timestamp (number), not ISO string
    const expiresAt = new Date(item.expires_at * 1000);
    const remaining = expiresAt.getTime() - Date.now();
    const remainingHours = Math.max(0, remaining / 3600000);

    const handleSubmit = async () => {
        const s = parseFloat(seconds);
        if (!s || s <= 0) return;
        setBusy(true);
        const ok = await updateItemTTL(item.id, s);
        setBusy(false);
        if (ok) onClose();
    };

    return (
        <div className="modal-overlay" onClick={onClose}>
            <div className="modal-box" onClick={(e) => e.stopPropagation()}>
                <div className="modal-header">
                    <h3>⏱️ 调整有效期</h3>
                    <button className="modal-close" onClick={onClose}>✕</button>
                </div>

                <div className="modal-body">
                    <div className="ttl-current">
                        当前剩余：<strong>{remainingHours.toFixed(1)}h</strong>
                        　到期：{expiresAt.toLocaleString()}
                    </div>

                    <div className="ttl-presets">
                        {PRESETS.map((p) => (
                            <button
                                key={p.seconds}
                                className={`preset-btn ${seconds === String(p.seconds) ? 'active' : ''}`}
                                onClick={() => setSeconds(String(p.seconds))}
                            >
                                {p.label}
                            </button>
                        ))}
                    </div>

                    <div className="ttl-input-row">
                        <input
                            type="number"
                            min="60"
                            step="3600"
                            value={seconds}
                            onChange={(e) => setSeconds(e.target.value)}
                            className="ttl-input"
                        />
                        <span className="ttl-unit">秒</span>
                        <span className="ttl-hint">
                            {seconds ? `= ${(parseFloat(seconds)/3600).toFixed(1)}h` : ''}
                        </span>
                    </div>
                </div>

                <div className="modal-footer">
                    <button className="btn btn-ghost-sm" onClick={onClose}>取消</button>
                    <button className="btn btn-primary" onClick={handleSubmit} disabled={busy}>
                        {busy ? '保存中…' : '确认'}
                    </button>
                </div>
            </div>
        </div>
    );
}
