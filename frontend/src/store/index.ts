/**
 * Zustand 全局状态管理
 * Store 只管理数据，不包含异步逻辑
 * 所有副作用在 Service 层处理
 */

import { create } from 'zustand';
import type { ClipboardItem, UploadTask, UploadStatus } from '../types';

// ============= 通知 =============

export type NotificationType = 'success' | 'error' | 'info';

export interface Notification {
    id: string;
    type: NotificationType;
    message: string;
    timestamp: number;
}

// ============= Store State =============

interface AppState {
    // 条目列表
    items: ClipboardItem[];
    itemsLoading: boolean;
    setItems: (items: ClipboardItem[]) => void;
    setItemsLoading: (loading: boolean) => void;
    updateItemById: (id: string, updated: ClipboardItem) => void;

    // 上传并发限制（来自 /api/system/status max_parallel_uploads）
    maxParallelUploads: number;
    setMaxParallelUploads: (n: number) => void;

    // 上传任务
    uploads: UploadTask[];
    addUpload: (task: UploadTask) => void;
    updateUpload: (uploadId: string, updates: Partial<UploadTask>) => void;
    updateUploadStatus: (uploadId: string, status: UploadStatus, error?: string) => void;
    incrementCompletedChunks: (uploadId: string) => void;
    removeUpload: (uploadId: string) => void;

    // 连接状态
    connected: boolean;
    setConnected: (connected: boolean) => void;

    // 通知
    notifications: Notification[];
    addNotification: (type: NotificationType, message: string) => void;
    removeNotification: (id: string) => void;

    // 全局错误
    error: string | null;
    setError: (error: string | null) => void;
}

// ============= Store 实现 =============

export const useStore = create<AppState>((set) => ({
    // 条目列表
    items: [],
    itemsLoading: false,
    setItems: (items) => set({ items }),
    setItemsLoading: (loading) => set({ itemsLoading: loading }),
    updateItemById: (id, updated) => set((s) => ({
        items: s.items.map((item) => item.id === id ? updated : item),
    })),

    // 上传并发限制（后端真值驱动）
    maxParallelUploads: 1, // conservative default until status is fetched
    setMaxParallelUploads: (n) => set({ maxParallelUploads: n }),

    // 上传任务
    uploads: [],
    addUpload: (task) => set((s) => ({ uploads: [...s.uploads, task] })),
    updateUpload: (uploadId, updates) => set((s) => ({
        uploads: s.uploads.map((u) =>
            u.uploadId === uploadId ? { ...u, ...updates } : u
        ),
    })),
    updateUploadStatus: (uploadId, status, error) => set((s) => ({
        uploads: s.uploads.map((u) =>
            u.uploadId === uploadId ? { ...u, status, error } : u
        ),
    })),
    incrementCompletedChunks: (uploadId) => set((s) => ({
        uploads: s.uploads.map((u) =>
            u.uploadId === uploadId
                ? { ...u, completedChunks: u.completedChunks + 1 }
                : u
        ),
    })),
    removeUpload: (uploadId) => set((s) => ({
        uploads: s.uploads.filter((u) => u.uploadId !== uploadId),
    })),

    // 连接状态
    connected: true,
    setConnected: (connected) => set({ connected }),

    // 通知
    notifications: [],
    addNotification: (type, message) => set((s) => ({
        notifications: [
            ...s.notifications,
            {
                id: `${Date.now()}-${Math.random().toString(36).slice(2)}`,
                type,
                message,
                timestamp: Date.now(),
            },
        ],
    })),
    removeNotification: (id) => set((s) => ({
        notifications: s.notifications.filter((n) => n.id !== id),
    })),

    // 全局错误
    error: null,
    setError: (error) => set({ error }),
}));

// 导出 getState 供 Service 层使用
export const getStoreState = useStore.getState;
