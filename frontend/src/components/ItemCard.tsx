/**
 * ItemCard v1.2 — Clipboard item card with pin, TTL, icon, and preview support
 */

import { useState } from 'react';
import type { ClipboardItem } from '../types';
import { downloadFile } from '../api/files';
import { deleteItem, pinItem, unpinItem } from '../services/itemService';
import { PreviewPopover } from './PreviewPopover';
import { TTLModal } from './TTLModal';
import { getFileIcon, getFileTypeLabel } from '../utils/iconMap';
import './ItemCard.css';

interface ItemCardProps {
    item: ClipboardItem;
}

function formatSize(bytes: number): string {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

// expires_at and created_at are Unix timestamps (seconds), not ISO strings
function formatRelativeTime(unixSec: number): string {
    const diffMs = Date.now() - unixSec * 1000;
    const diffSec = Math.floor(diffMs / 1000);
    const diffMin = Math.floor(diffSec / 60);
    const diffHour = Math.floor(diffMin / 60);
    const diffDay = Math.floor(diffHour / 24);

    if (diffSec < 60) return '刚刚';
    if (diffMin < 60) return `${diffMin}分钟前`;
    if (diffHour < 24) return `${diffHour}小时前`;
    if (diffDay < 7) return `${diffDay}天前`;
    return new Date(unixSec * 1000).toLocaleDateString();
}

function formatTTLRemaining(expiresAtUnix: number): string {
    const rem = expiresAtUnix * 1000 - Date.now();
    if (rem <= 0) return '已过期';
    const h = rem / 3600000;
    if (h < 1) return `${Math.floor(h * 60)}分钟`;
    if (h < 24) return `${h.toFixed(1)}小时`;
    return `${(h / 24).toFixed(1)}天`;
}

export function ItemCard({ item }: ItemCardProps) {
    const [showTTL, setShowTTL] = useState(false);
    const [pinBusy, setPinBusy] = useState(false);

    const isPinned = item.is_pinned ?? false;
    const icon = getFileIcon(item.type, item.extension, item.mime_type);
    const typeLabel = item.type === 'text' ? 'TEXT' : getFileTypeLabel(item.extension, item.mime_type);

    const handleDownload = () => {
        if (item.type === 'text') {
            if (item.content) {
                navigator.clipboard.writeText(item.content);
            }
        } else {
            downloadFile(item.id, item.title);
        }
    };

    const handleDelete = async () => {
        if (confirm(`确定删除 "${item.title}"？`)) {
            await deleteItem(item.id);
        }
    };

    const handlePin = async () => {
        if (pinBusy) return;
        setPinBusy(true);
        if (isPinned) {
            await unpinItem(item.id);
        } else {
            await pinItem(item.id);
        }
        setPinBusy(false);
    };

    return (
        <>
            <PreviewPopover item={item}>
                <div className={`item-card ${isPinned ? 'item-pinned' : ''}`}>
                    {/* Pin badge */}
                    {isPinned && <span className="pin-badge" title="已置顶">📌</span>}

                    {/* Batch badge */}
                    {item.batch_id && (
                        <span className="batch-badge" title={`批次: ${item.batch_display_name ?? item.batch_id}`}>
                            📦 {item.batch_display_name ?? '批次'}
                        </span>
                    )}

                    <div className="item-icon">{icon}</div>

                    <div className="item-info">
                        <div className="item-title" title={item.title}>
                            {item.relative_path ? (
                                <span className="item-relative-path">{item.relative_path}</span>
                            ) : item.title}
                        </div>
                        <div className="item-meta">
                            <span className="item-type-badge">{typeLabel}</span>
                            {item.type !== 'text' && (
                                <span className="item-size">{formatSize(item.size)}</span>
                            )}
                            <span className="item-time" title={new Date(item.created_at * 1000).toLocaleString()}>
                                {formatRelativeTime(item.created_at)}
                            </span>
                            {isPinned ? (
                                <span className="item-ttl item-ttl-pinned" title="置顶条目豁免 TTL 清理">
                                    📌 Pinned / No TTL Cleanup
                                </span>
                            ) : (
                                <span className="item-ttl" title="剩余有效期">
                                    ⏱ {formatTTLRemaining(item.expires_at)}
                                </span>
                            )}
                            {item.preview_supported && (
                                <span className="preview-hint" title="悬停预览">👁</span>
                            )}
                        </div>
                    </div>

                    <div className="item-actions">
                        {/* Pin / Unpin */}
                        <button
                            className={`btn-action ${isPinned ? 'btn-pinned' : 'btn-pin'}`}
                            onClick={handlePin}
                            disabled={pinBusy}
                            title={isPinned ? '取消置顶' : '置顶（豁免清理）'}
                        >
                            {isPinned ? '📍' : '📌'}
                        </button>

                        {/* TTL adjust */}
                        {!isPinned && (
                            <button
                                className="btn-action btn-ttl"
                                onClick={() => setShowTTL(true)}
                                title="调整有效期"
                            >
                                ⏱️
                            </button>
                        )}

                        {/* Download / Copy */}
                        <button
                            className="btn-action btn-download"
                            onClick={handleDownload}
                            title={item.type === 'text' ? '复制到剪贴板' : '下载'}
                        >
                            {item.type === 'text' ? '📋' : '⬇️'}
                        </button>

                        {/* Delete */}
                        <button
                            className="btn-action btn-delete"
                            onClick={handleDelete}
                            title="删除"
                        >
                            🗑️
                        </button>
                    </div>
                </div>
            </PreviewPopover>

            {showTTL && (
                <TTLModal item={item} onClose={() => setShowTTL(false)} />
            )}
        </>
    );
}
