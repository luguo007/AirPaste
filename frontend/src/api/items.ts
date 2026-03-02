/**
 * 条目管理 API
 * 严格映射后端接口，不包含任何状态逻辑
 */

import type { ClipboardItem, ApiError } from '../types';

const BASE_URL = '';  // 使用 Vite 代理

/**
 * 获取条目列表
 * GET /api/items
 */
export async function getItems(): Promise<ClipboardItem[]> {
    const res = await fetch(`${BASE_URL}/api/items`);
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/**
 * 创建文本条目
 * POST /api/items
 */
export async function createTextItem(
    content: string,
    ttl?: string
): Promise<ClipboardItem> {
    const res = await fetch(`${BASE_URL}/api/items`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ content, ttl }),
    });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/**
 * 删除条目
 * DELETE /api/items/{id}
 */
export async function deleteItem(id: string): Promise<void> {
    const res = await fetch(`${BASE_URL}/api/items/${id}`, {
        method: 'DELETE',
    });
    if (res.status !== 204) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
}
