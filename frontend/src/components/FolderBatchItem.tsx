/**
 * FolderBatchItem — v1.2 批次聚合卡片 (INV-11 / Phase 5.7)
 *
 * 按 batch_id 聚合后只渲染一张卡片（目录名 + 文件数 + 总大小）
 * 悬停时调用 GET /api/batches/{batch_id} 展示子文件列表
 */

import { useState, useRef, useCallback, useEffect } from 'react';
import { getBatch } from '../api/preview';
import { deleteItem, pinItem, unpinItem } from '../services/itemService';
import type { ClipboardItem, BatchDetail } from '../types';
import './FolderBatchItem.css';

interface FolderBatchItemProps {
    /** All items sharing the same batch_id — must have at least one entry */
    batchItems: ClipboardItem[];
}

function formatBytes(b: number): string {
    if (b === 0) return '0 B';
    const k = 1024;
    const units = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(b) / Math.log(k));
    return `${(b / Math.pow(k, i)).toFixed(1)} ${units[i]}`;
}

const BATCH_CACHE = new Map<string, BatchDetail>();

export function FolderBatchItem({ batchItems }: FolderBatchItemProps) {
    const first = batchItems[0];
    const batchId = first.batch_id!;
    const displayName = first.batch_display_name || '文件夹批次';
    const totalSize = batchItems.reduce((acc, it) => acc + it.size, 0);
    const isPinned = batchItems.every((it) => it.is_pinned);

    const [hoverDetail, setHoverDetail] = useState<BatchDetail | null>(null);
    const [loadingDetail, setLoadingDetail] = useState(false);
    const [pinBusy, setPinBusy] = useState(false);
    const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

    const loadDetail = useCallback(async () => {
        if (BATCH_CACHE.has(batchId)) {
            setHoverDetail(BATCH_CACHE.get(batchId)!);
            return;
        }
        setLoadingDetail(true);
        try {
            const d = await getBatch(batchId);
            BATCH_CACHE.set(batchId, d);
            setHoverDetail(d);
        } catch {
            // silently fail
        } finally {
            setLoadingDetail(false);
        }
    }, [batchId]);

    const onEnter = useCallback(() => {
        timerRef.current = setTimeout(loadDetail, 300);
    }, [loadDetail]);

    const onLeave = useCallback(() => {
        if (timerRef.current) clearTimeout(timerRef.current);
        setHoverDetail(null);
    }, []);

    useEffect(() => () => { if (timerRef.current) clearTimeout(timerRef.current); }, []);

    const handleDownload = () => {
        const link = document.createElement('a');
        link.href = `/api/batches/${batchId}/download`;
        link.download = `${displayName}.zip`;
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
    };

    const handleDelete = async () => {
        if (confirm(`确定删除文件夹 "${displayName}"？`)) {
            // Delete all items in this batch
            await Promise.all(batchItems.map(item => deleteItem(item.id)));
        }
    };

    const handlePin = async () => {
        if (pinBusy) return;
        setPinBusy(true);
        try {
            if (isPinned) {
                await Promise.all(batchItems.map(item => unpinItem(item.id)));
            } else {
                await Promise.all(batchItems.map(item => pinItem(item.id)));
            }
        } finally {
            setPinBusy(false);
        }
    };

    return (
        <div
            className={`folder-batch-item ${isPinned ? 'batch-pinned' : ''}`}
            onMouseEnter={onEnter}
            onMouseLeave={onLeave}
        >
            {isPinned && <span className="pin-badge" title="全部已置顶">📌</span>}

            {/* Changed from 📦 to 📁 to correctly represent a folder */}
            <div className="batch-icon">📁</div>

            <div className="batch-info">
                <div className="batch-name">{displayName}</div>
                <div className="batch-meta">
                    <span className="batch-count">{batchItems.length} 个文件</span>
                    <span className="batch-size">{formatBytes(totalSize)}</span>
                    {isPinned && (
                        <span className="batch-pinned-label" title="置顶后豁免 TTL 清理">
                            📌 Pinned / No TTL Cleanup
                        </span>
                    )}
                </div>
            </div>

            <div className="item-actions">
                <button
                    className={`btn-action ${isPinned ? 'btn-pinned' : 'btn-pin'}`}
                    onClick={handlePin}
                    disabled={pinBusy}
                    title={isPinned ? '取消置顶' : '置顶（豁免清理）'}
                >
                    {isPinned ? '📍' : '📌'}
                </button>

                <button
                    className="btn-action btn-download"
                    onClick={handleDownload}
                    title="打包为 ZIP 下载"
                >
                    ⬇️
                </button>

                <button
                    className="btn-action btn-delete"
                    onClick={handleDelete}
                    title="删除文件夹"
                >
                    🗑️
                </button>
            </div>

            {/* Hover detail popover */}
            {(loadingDetail || hoverDetail) && (
                <div className="batch-popover">
                    {loadingDetail && <div className="batch-popover-loading">⏳ 加载中…</div>}
                    {hoverDetail && (
                        <div className="batch-popover-content">
                            <div className="batch-popover-header">
                                📁 {hoverDetail.display_name}
                                <span className="batch-popover-count">{hoverDetail.file_count} 个文件</span>
                                {hoverDetail.truncated && <span className="batch-popover-truncated">（已截断）</span>}
                            </div>
                            <ul className="batch-entry-list">
                                {hoverDetail.entries.map((e) => (
                                    <li key={e.item_id} className="batch-entry">
                                        <span className="entry-path">{e.relative_path || e.name}</span>
                                        <span className="entry-size">{formatBytes(e.size)}</span>
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}
