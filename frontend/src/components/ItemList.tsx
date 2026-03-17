/**
 * ItemList v1.2 — 批次聚合渲染 (INV-11)
 * - 按 batch_id 分组：同一批次用 FolderBatchItem 渲染一张聚合卡片
 * - 普通条目用 ItemCard 渲染
 * - SortBar 控制服务端排序
 */

import { useState, useEffect } from 'react';
import { useItems, fetchItems } from '../services/itemService';
import { ItemCard } from './ItemCard';
import { FolderBatchItem } from './FolderBatchItem';
import { SortBar } from './SortBar';
import type { ClipboardItem, SortBy, SortOrder } from '../types';
import './ItemList.css';

type ListEntry =
    | { kind: 'single'; item: ClipboardItem }
    | { kind: 'batch'; batchId: string; items: ClipboardItem[] };

function buildEntries(items: ClipboardItem[]): ListEntry[] {
    const batchMap = new Map<string, ClipboardItem[]>();
    const entries: ListEntry[] = [];

    for (const item of items) {
        if (item.batch_id) {
            const existing = batchMap.get(item.batch_id);
            if (!existing) {
                const arr: ClipboardItem[] = [item];
                batchMap.set(item.batch_id, arr);
                entries.push({ kind: 'batch', batchId: item.batch_id, items: arr });
            } else {
                existing.push(item);
            }
        } else {
            entries.push({ kind: 'single', item });
        }
    }
    return entries;
}

export function ItemList() {
    const { items, loading } = useItems();
    const [sortBy, setSortBy] = useState<SortBy>('ttl_remaining');
    const [sortOrder, setSortOrder] = useState<SortOrder>('asc');

    useEffect(() => {
        fetchItems(sortBy, sortOrder);
    }, [sortBy, sortOrder]);

    const handleSortChange = (newBy: SortBy, newOrder: SortOrder) => {
        setSortBy(newBy);
        setSortOrder(newOrder);
    };

    if (loading && items.length === 0) {
        return (
            <div className="item-list-empty">
                <div className="loading-spinner"></div>
                <p>加载中...</p>
            </div>
        );
    }

    if (items.length === 0) {
        return (
            <div className="item-list-empty">
                <div className="empty-icon">📭</div>
                <p>剪贴板为空</p>
                <p className="empty-hint">粘贴文本或上传文件开始使用</p>
            </div>
        );
    }

    const entries = buildEntries(items);

    return (
        <div className="item-list-wrap">
            <div className="item-list-toolbar">
                <SortBar sortBy={sortBy} sortOrder={sortOrder} onChange={handleSortChange} />
                <span className="item-count">{entries.length} 条</span>
            </div>
            <div className="item-list">
                {entries.map((entry) =>
                    entry.kind === 'batch' ? (
                        <FolderBatchItem
                            key={entry.batchId}
                            batchItems={entry.items}
                        />
                    ) : (
                        <ItemCard key={entry.item.id} item={entry.item} />
                    )
                )}
            </div>
        </div>
    );
}
