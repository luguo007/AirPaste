/**
 * 预览 + 批次 API — v1.2
 * getPreview 支持 AbortSignal（由 PreviewPopover 传入）
 */

import type { PreviewResponse, BatchDetail, ApiError } from '../types';

const BASE_URL = '';

/**
 * GET /api/items/{id}/preview
 * @param signal — AbortController signal; request is cancelled if user leaves before response
 */
export async function getPreview(id: string, signal?: AbortSignal): Promise<PreviewResponse> {
    const res = await fetch(`${BASE_URL}/api/items/${id}/preview`, { signal });
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}

/** GET /api/batches/{batch_id} */
export async function getBatch(batchId: string): Promise<BatchDetail> {
    const res = await fetch(`${BASE_URL}/api/batches/${batchId}`);
    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
    return res.json();
}
