/**
 * 条目服务层 (v1.2)
 * TTL 服务使用 ttl_seconds（API 总表 §7.4）
 */

import * as api from '../api/items';
import { useStore, getStoreState } from '../store';
import { getErrorMessage } from '../types';
import type { SortBy, SortOrder } from '../types';

/** 获取条目列表（支持排序参数） */
export async function fetchItems(sortBy?: SortBy, sortOrder?: SortOrder): Promise<void> {
    const { setItems, setItemsLoading, setError, setConnected } = getStoreState();
    setItemsLoading(true);
    try {
        const items = await api.getItems(sortBy, sortOrder);
        setItems(items);
        setError(null);
        setConnected(true);
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '获取列表失败';
        setError(getErrorMessage(errorMsg));
        if (errorMsg.includes('fetch') || errorMsg.includes('network')) {
            setConnected(false);
        }
    } finally {
        setItemsLoading(false);
    }
}

/** 创建文本条目 */
export async function createTextItem(content: string, ttl?: string): Promise<boolean> {
    const { setError, addNotification } = getStoreState();
    try {
        await api.createTextItem(content, ttl);
        await fetchItems();
        addNotification('success', '文本已创建');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '创建失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/** 删除条目 */
export async function deleteItem(id: string): Promise<boolean> {
    const { setError, addNotification } = getStoreState();
    try {
        await api.deleteItem(id);
        await fetchItems();
        addNotification('success', '已删除');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '删除失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/** Pin 条目（置顶，豁免 TTL 清除） */
export async function pinItem(id: string): Promise<boolean> {
    const { setError, addNotification, updateItemById } = getStoreState();
    try {
        const updated = await api.pinItem(id);
        updateItemById(id, updated);
        addNotification('success', '已置顶');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : 'Pin 失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/** Unpin 条目 */
export async function unpinItem(id: string): Promise<boolean> {
    const { setError, addNotification, updateItemById } = getStoreState();
    try {
        const updated = await api.unpinItem(id);
        updateItemById(id, updated);
        addNotification('success', '已取消置顶');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : 'Unpin 失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/**
 * 调整条目 TTL
 * @param ttlSeconds — seconds (API 总表 §7.4 sends ttl_seconds)
 */
export async function updateItemTTL(id: string, ttlSeconds: number): Promise<boolean> {
    const { setError, addNotification, updateItemById } = getStoreState();
    try {
        const updated = await api.updateItemTTL(id, ttlSeconds);
        updateItemById(id, updated);
        const hours = (ttlSeconds / 3600).toFixed(1);
        addNotification('success', `TTL 已更新为 ${hours}h`);
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : 'TTL 更新失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/** Hook: 使用条目列表 */
export function useItems() {
    const items = useStore((s) => s.items);
    const loading = useStore((s) => s.itemsLoading);
    return { items, loading };
}

/** Hook: 使用错误状态 */
export function useError() {
    const error = useStore((s) => s.error);
    const setError = useStore((s) => s.setError);
    return { error, setError };
}

/** Hook: 使用连接状态 */
export function useConnected() {
    return useStore((s) => s.connected);
}
