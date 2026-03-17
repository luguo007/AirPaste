/**
 * 条目管理 API (v1.2)
 * 严格映射后端接口，不含状态逻辑
 * DELETE 返回 {ok:true}；TTL 使用 ttl_seconds
 */

import type { ClipboardItem, ApiError, SortBy, SortOrder } from '../types';

const BASE_URL = '';

/** GET /api/items?sort_by=&sort_order= */
export async function getItems(sortBy?: SortBy, sortOrder?: SortOrder): Promise<ClipboardItem[]> {
    const params = new URLSearchParams();
    if (sortBy) params.set('sort_by', sortBy);
    if (sortOrder) params.set('sort_order', sortOrder);
    const qs = params.toString() ? `?${params.toString()}` : '';
    const res = await fetch(`${BASE_URL}/api/items${qs}`);
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/** POST /api/items */
export async function createTextItem(content: string, ttl?: string): Promise<ClipboardItem> {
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
 * DELETE /api/items/{id}
 * 后端返回 200 { "ok": true }（API 总表 §7.6）
 */
export async function deleteItem(id: string): Promise<void> {
    const res = await fetch(`${BASE_URL}/api/items/${id}`, { method: 'DELETE' });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    // Response body is {"ok":true} — we ignore it, just confirm success
}

/** POST /api/items/{id}/pin → ItemDTO */
export async function pinItem(id: string): Promise<ClipboardItem> {
    const res = await fetch(`${BASE_URL}/api/items/${id}/pin`, { method: 'POST' });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/** POST /api/items/{id}/unpin → ItemDTO */
export async function unpinItem(id: string): Promise<ClipboardItem> {
    const res = await fetch(`${BASE_URL}/api/items/${id}/unpin`, { method: 'POST' });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/**
 * POST /api/items/{id}/ttl  { "ttl_seconds": number }
 * API 总表 §7.4 — 字段为 ttl_seconds 而非 ttl_hours
 */
export async function updateItemTTL(id: string, ttlSeconds: number): Promise<ClipboardItem> {
    const res = await fetch(`${BASE_URL}/api/items/${id}/ttl`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ttl_seconds: ttlSeconds }),
    });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}
