/**
 * ItemCard 组件
 * 显示单个条目卡片
 */

import type { ClipboardItem } from '../types';
import { downloadFile } from '../api/files';
import { deleteItem } from '../services/itemService';
import './ItemCard.css';

interface ItemCardProps {
    item: ClipboardItem;
}

/**
 * 格式化文件大小
 */
function formatSize(bytes: number): string {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}

/**
 * 格式化相对时间
 */
function formatRelativeTime(dateStr: string): string {
    const date = new Date(dateStr);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffSec = Math.floor(diffMs / 1000);
    const diffMin = Math.floor(diffSec / 60);
    const diffHour = Math.floor(diffMin / 60);
    const diffDay = Math.floor(diffHour / 24);

    if (diffSec < 60) return '刚刚';
    if (diffMin < 60) return `${diffMin}分钟前`;
    if (diffHour < 24) return `${diffHour}小时前`;
    if (diffDay < 7) return `${diffDay}天前`;
    return date.toLocaleDateString();
}

/**
 * 获取条目图标
 */
function getItemIcon(type: string): string {
    switch (type) {
        case 'text': return '📄';
        case 'image': return '🖼️';
        case 'file': return '📁';
        default: return '📎';
    }
}

export function ItemCard({ item }: ItemCardProps) {
    const handleDownload = () => {
        if (item.type === 'text') {
            // 文本直接复制到剪贴板
            if (item.content) {
                navigator.clipboard.writeText(item.content);
                alert('已复制到剪贴板');
            }
        } else {
            // 文件触发浏览器下载
            downloadFile(item.id, item.title);
        }
    };

    const handleDelete = async () => {
        if (confirm(`确定删除 "${item.title}"？`)) {
            await deleteItem(item.id);
        }
    };

    return (
        <div className="item-card">
            <div className="item-icon">{getItemIcon(item.type)}</div>

            <div className="item-info">
                <div className="item-title" title={item.title}>
                    {item.title}
                </div>
                <div className="item-meta">
                    <span className="item-type">{item.type}</span>
                    {item.type !== 'text' && (
                        <span className="item-size">{formatSize(item.size)}</span>
                    )}
                    <span className="item-time">{formatRelativeTime(item.created_at)}</span>
                </div>
            </div>

            <div className="item-actions">
                <button
                    className="btn-action btn-download"
                    onClick={handleDownload}
                    title={item.type === 'text' ? '复制' : '下载'}
                >
                    {item.type === 'text' ? '📋' : '⬇️'}
                </button>
                <button
                    className="btn-action btn-delete"
                    onClick={handleDelete}
                    title="删除"
                >
                    🗑️
                </button>
            </div>
        </div>
    );
}
