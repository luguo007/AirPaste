/**
 * WebSocket 客户端
 * 用于接收后端事件通知，触发列表刷新
 */

import type { WSEvent } from '../types';
import { fetchItems } from '../services/itemService';
import { getStoreState } from '../store';

let ws: WebSocket | null = null;
let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
const RECONNECT_DELAY = 3000; // 3秒后重连

/**
 * 获取 WebSocket URL
 */
function getWsUrl(): string {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const host = window.location.host;
    return `${protocol}//${host}/api/ws`;
}

/**
 * 连接 WebSocket
 */
export function connectWebSocket(): void {
    if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
        return; // 已连接或正在连接
    }

    // 清理重连定时器
    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }

    try {
        ws = new WebSocket(getWsUrl());

        ws.onopen = () => {
            console.log('[WS] Connected');
            getStoreState().setConnected(true);
        };

        ws.onclose = (event) => {
            console.log('[WS] Disconnected:', event.code, event.reason);
            getStoreState().setConnected(false);
            ws = null;

            // 自动重连
            reconnectTimer = setTimeout(() => {
                console.log('[WS] Attempting reconnect...');
                connectWebSocket();
            }, RECONNECT_DELAY);
        };

        ws.onerror = (error) => {
            console.error('[WS] Error:', error);
        };

        ws.onmessage = (event) => {
            try {
                const data: WSEvent = JSON.parse(event.data);
                console.log('[WS] Event:', data.type, data.data);

                // 收到任何条目变化事件，立即刷新列表
                if (['item_created', 'item_deleted', 'item_expired'].includes(data.type)) {
                    fetchItems();
                }
            } catch (e) {
                console.error('[WS] Failed to parse message:', e);
            }
        };
    } catch (e) {
        console.error('[WS] Failed to connect:', e);
        getStoreState().setConnected(false);

        // 连接失败也要重试
        reconnectTimer = setTimeout(() => {
            console.log('[WS] Attempting reconnect after error...');
            connectWebSocket();
        }, RECONNECT_DELAY);
    }
}

/**
 * 断开 WebSocket
 */
export function disconnectWebSocket(): void {
    if (reconnectTimer) {
        clearTimeout(reconnectTimer);
        reconnectTimer = null;
    }

    if (ws) {
        ws.close();
        ws = null;
    }
}

/**
 * 检查 WebSocket 连接状态
 */
export function isWebSocketConnected(): boolean {
    return ws !== null && ws.readyState === WebSocket.OPEN;
}
