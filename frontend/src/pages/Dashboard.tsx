/**
 * Dashboard 页面
 * 主页面容器
 */

import { useState, useEffect } from 'react';
import { ItemList } from '../components/ItemList';
import { UploadButton } from '../components/UploadButton';
import { UploadProgress } from '../components/UploadProgress';
import { TextInput } from '../components/TextInput';
import { Toast } from '../components/Toast';
import { usePolling, refresh } from '../hooks/usePolling';
import { connectWebSocket, disconnectWebSocket } from '../ws/client';
import { useConnected } from '../services/itemService';
import './Dashboard.css';

export function Dashboard() {
    const [showTextInput, setShowTextInput] = useState(false);
    const connected = useConnected();

    // 启用轮询
    usePolling(true);

    // WebSocket 连接
    useEffect(() => {
        connectWebSocket();
        return () => {
            disconnectWebSocket();
        };
    }, []);

    return (
        <div className="dashboard">
            {/* 顶栏 */}
            <header className="dashboard-header">
                <div className="header-left">
                    <h1 className="app-title">📋 AirPaste</h1>
                </div>
                <div className="header-right">
                    <span className={`connection-status ${connected ? 'connected' : 'disconnected'}`}>
                        <span className="status-dot"></span>
                        {connected ? '已连接' : '已断开'}
                    </span>
                    <button className="btn-icon" onClick={refresh} title="刷新">
                        🔄
                    </button>
                </div>
            </header>

            {/* 操作区 */}
            <div className="dashboard-actions">
                <button
                    className="btn btn-primary"
                    onClick={() => setShowTextInput(true)}
                >
                    📝 粘贴文本
                </button>
                <UploadButton />
            </div>

            {/* 条目列表 */}
            <main className="dashboard-main">
                <ItemList />
            </main>

            {/* 上传进度 悬浮 */}
            <UploadProgress />

            {/* 全局通知 */}
            <Toast />

            {/* 文本输入弹窗 */}
            {showTextInput && (
                <TextInput onClose={() => setShowTextInput(false)} />
            )}
        </div>
    );
}
