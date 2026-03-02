/**
 * 上传服务层
 * 实现完整的上传状态机
 * 
 * 状态流转：
 * idle → uploading → completed
 *                  ↘ failed
 *                  ↘ aborted
 */

import * as api from '../api/upload';
import { useStore, getStoreState } from '../store';
import { fetchItems } from './itemService';
import { getErrorMessage, type UploadTask } from '../types';

/**
 * 上传文件
 * 实现完整的分片上传流程
 */
export async function uploadFile(file: File, ttl?: string): Promise<boolean> {
    const {
        addUpload,
        updateUploadStatus,
        incrementCompletedChunks,
        removeUpload,
        addNotification,
    } = getStoreState();

    let uploadId = '';

    try {
        // 1. 初始化上传
        const session = await api.initUpload(
            file.name,
            file.size,
            file.type || 'application/octet-stream'
        );

        uploadId = session.upload_id;

        // 创建上传任务并添加到 Store
        const task: UploadTask = {
            uploadId: session.upload_id,
            filename: file.name,
            totalSize: file.size,
            chunkSize: session.chunk_size,
            chunkCount: session.chunk_count,
            completedChunks: 0,
            status: 'uploading',
        };

        addUpload(task);

        // 2. 串行上传分片
        for (let i = 0; i < session.chunk_count; i++) {
            // 检查是否被取消
            const currentTask = getStoreState().uploads.find((u) => u.uploadId === uploadId);
            if (currentTask?.status === 'aborted') {
                // 调用后端取消
                await api.abortUpload(uploadId);
                return false;
            }

            const start = i * session.chunk_size;
            const end = Math.min(start + session.chunk_size, file.size);
            const chunk = file.slice(start, end);

            await api.uploadChunk(session.upload_id, i, chunk);

            // 更新进度
            incrementCompletedChunks(uploadId);
        }

        // 3. 完成上传（注意：只能调用一次）
        await api.completeUpload(session.upload_id, ttl);

        // 更新状态为完成
        updateUploadStatus(uploadId, 'completed');

        // 刷新列表
        await fetchItems();

        addNotification('success', `${file.name} 上传成功`);

        // 3秒后移除完成的任务
        setTimeout(() => {
            removeUpload(uploadId);
        }, 3000);

        return true;

    } catch (e) {
        const errorMsg = e instanceof Error ? e.message : '上传失败';
        const friendlyMsg = getErrorMessage(errorMsg);

        if (uploadId) {
            updateUploadStatus(uploadId, 'failed', friendlyMsg);

            // 尝试取消上传以释放后端资源
            try {
                await api.abortUpload(uploadId);
            } catch {
                // 忽略取消失败
            }
        }

        addNotification('error', friendlyMsg);
        return false;
    }
}

/**
 * 取消上传
 */
export async function cancelUpload(uploadId: string): Promise<void> {
    const { updateUploadStatus, addNotification } = getStoreState();

    // 先更新状态，让上传循环检测到取消
    updateUploadStatus(uploadId, 'aborted');

    // 调用后端取消
    try {
        await api.abortUpload(uploadId);
    } catch {
        // 忽略，可能 session 已不存在
    }

    addNotification('info', '上传已取消');
}

/**
 * 获取上传进度百分比
 */
export function getUploadProgress(task: UploadTask): number {
    if (task.chunkCount === 0) return 0;
    return Math.round((task.completedChunks / task.chunkCount) * 100);
}

/**
 * Hook: 使用上传任务列表
 */
export function useUploads() {
    return useStore((s) => s.uploads);
}

/**
 * Hook: 获取活跃上传数量
 */
export function useActiveUploadsCount() {
    return useStore((s) =>
        s.uploads.filter((u) => u.status === 'uploading').length
    );
}
