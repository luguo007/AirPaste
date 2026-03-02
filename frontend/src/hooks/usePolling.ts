/**
 * 轮询 Hook
 * 每 5 秒刷新条目列表
 */

import { useEffect, useRef } from 'react';
import { fetchItems } from '../services/itemService';

const POLLING_INTERVAL = 5000; // 5秒

/**
 * 使用轮询刷新条目列表
 * @param enabled 是否启用轮询
 */
export function usePolling(enabled: boolean = true): void {
    const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

    useEffect(() => {
        // 立即获取一次
        fetchItems();

        if (!enabled) {
            return;
        }

        // 设置轮询
        intervalRef.current = setInterval(() => {
            fetchItems();
        }, POLLING_INTERVAL);

        // 清理
        return () => {
            if (intervalRef.current) {
                clearInterval(intervalRef.current);
                intervalRef.current = null;
            }
        };
    }, [enabled]);
}

/**
 * 手动刷新
 */
export function refresh(): void {
    fetchItems();
}
