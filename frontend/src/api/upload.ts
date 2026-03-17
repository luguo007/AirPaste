/**
 * 分片上传 API
 * 严格映射后端接口，不包含任何状态逻辑
 */

import type { UploadSession, ApiError } from '../types';

const BASE_URL = '';  // 使用 Vite 代理

/**
 * 初始化上传
 * POST /api/upload/init
 * batchId, batchDisplayName, relativePath are optional (for directory upload)
 */
export async function initUpload(
    filename: string,
    size: number,
    mimeType: string,
    batchId?: string,
    batchDisplayName?: string,
    relativePath?: string,
): Promise<UploadSession> {
    const res = await fetch(`${BASE_URL}/api/upload/init`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            filename,
            size,
            mime_type: mimeType,
            ...(batchId ? { batch_id: batchId } : {}),
            ...(batchDisplayName ? { batch_display_name: batchDisplayName } : {}),
            ...(relativePath ? { relative_path: relativePath } : {}),
        }),
    });

    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }

    return res.json();
}

/**
 * 上传单个分片
 * POST /api/upload/chunk?upload_id={id}&index={i}
 */
export async function uploadChunk(
    uploadId: string,
    index: number,
    chunk: Blob
): Promise<void> {
    const res = await fetch(
        `${BASE_URL}/api/upload/chunk?upload_id=${uploadId}&index=${index}`,
        {
            method: 'POST',
            body: chunk,
        }
    );

    if (!res.ok && res.status !== 204) {
        // 409 Conflict (chunk already uploaded) 可以忽略
        if (res.status === 409) {
            return;
        }
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }
}

/**
 * 完成上传
 * POST /api/upload/complete
 * 注意：只能调用一次，调用后 session 立即销毁
 */
export async function completeUpload(
    uploadId: string,
    ttl?: string
): Promise<{ id: string }> {
    const res = await fetch(`${BASE_URL}/api/upload/complete`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ upload_id: uploadId, ttl }),
    });

    if (!res.ok) {
        const err: ApiError = await res.json();
        throw new Error(err.error);
    }

    return res.json();
}

/**
 * 取消上传
 * POST /api/upload/abort
 */
export async function abortUpload(uploadId: string): Promise<void> {
    const res = await fetch(`${BASE_URL}/api/upload/abort`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ upload_id: uploadId }),
    });

    // 无论成功与否都不抛错，因为可能 session 已经不存在
    if (!res.ok && res.status !== 204 && res.status !== 404) {
        console.warn('Abort upload warning:', res.status);
    }
}
