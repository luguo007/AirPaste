/**
 * 条目服务层
 * 唯一允许存在业务逻辑的位置：调用 API + 更新 Store
 */

import * as api from '../api/items';
import { useStore, getStoreState } from '../store';
import { getErrorMessage } from '../types';

/**
 * 获取条目列表
 */
export async function fetchItems(): Promise<void> {
    const { setItems, setItemsLoading, setError, setConnected } = getStoreState();

    setItemsLoading(true);
    try {
        const items = await api.getItems();
        setItems(items);
        setError(null);
        setConnected(true);
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '获取列表失败';
        setError(getErrorMessage(errorMsg));
        // 网络错误时设置连接状态为断开
        if (errorMsg.includes('fetch') || errorMsg.includes('network')) {
            setConnected(false);
        }
    } finally {
        setItemsLoading(false);
    }
}

/**
 * 创建文本条目
 */
export async function createTextItem(content: string, ttl?: string): Promise<boolean> {
    const { setError, addNotification } = getStoreState();

    try {
        await api.createTextItem(content, ttl);
        await fetchItems(); // 刷新列表
        addNotification('success', '文本已创建');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '创建失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/**
 * 删除条目
 */
export async function deleteItem(id: string): Promise<boolean> {
    const { setError, addNotification } = getStoreState();

    try {
        await api.deleteItem(id);
        await fetchItems(); // 刷新列表
        addNotification('success', '已删除');
        return true;
    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '删除失败';
        setError(getErrorMessage(errorMsg));
        addNotification('error', getErrorMessage(errorMsg));
        return false;
    }
}

/**
 * Hook: 使用条目列表
 * 注意：分开选择 items 和 loading 以避免无限重渲染
 */
export function useItems() {
    const items = useStore((s) => s.items);
    const loading = useStore((s) => s.itemsLoading);
    return { items, loading };
}

/**
 * Hook: 使用错误状态
 */
export function useError() {
    const error = useStore((s) => s.error);
    const setError = useStore((s) => s.setError);
    return { error, setError };
}

/**
 * Hook: 使用连接状态
 */
export function useConnected() {
    return useStore((s) => s.connected);
}
