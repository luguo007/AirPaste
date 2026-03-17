/**
 * Dashboard v1.2 — Main page with tabbed layout
 */

import { useState, useEffect } from 'react';
import { ItemList } from '../components/ItemList';
import { UploadButton } from '../components/UploadButton';
import { FolderUploadButton } from '../components/FolderUploadButton';
import { UploadProgress } from '../components/UploadProgress';
import { TextInput } from '../components/TextInput';
import { Toast } from '../components/Toast';
import { SystemStatusTab } from '../components/SystemStatusTab';
import { usePolling, refresh } from '../hooks/usePolling';
import { connectWebSocket, disconnectWebSocket } from '../ws/client';
import { useConnected } from '../services/itemService';
import './Dashboard.css';

type Tab = 'list' | 'status';

export function Dashboard() {
    const [showTextInput, setShowTextInput] = useState(false);
    const [activeTab, setActiveTab] = useState<Tab>('list');
    const connected = useConnected();

    usePolling(activeTab === 'list');

    useEffect(() => {
        connectWebSocket();
        return () => { disconnectWebSocket(); };
    }, []);

    return (
        <div className="dashboard">
            {/* 顶栏 */}
            <header className="dashboard-header">
                <div className="header-left">
                    <h1 className="app-title">📋 AirPaste</h1>
                    <nav className="tab-nav">
                        <button
                            className={`tab-btn ${activeTab === 'list' ? 'active' : ''}`}
                            onClick={() => setActiveTab('list')}
                        >
                            列表
                        </button>
                        <button
                            className={`tab-btn ${activeTab === 'status' ? 'active' : ''}`}
                            onClick={() => setActiveTab('status')}
                        >
                            系统状态
                        </button>
                    </nav>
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

            {/* 操作区 (only in list tab) */}
            {activeTab === 'list' && (
                <div className="dashboard-actions">
                    <button
                        className="btn btn-primary"
                        onClick={() => setShowTextInput(true)}
                    >
                        📝 粘贴文本
                    </button>
                    <UploadButton />
                    <FolderUploadButton />
                </div>
            )}

            {/* 主内容 */}
            <main className="dashboard-main">
                {activeTab === 'list' ? <ItemList /> : <SystemStatusTab />}
            </main>

            {/* 上传进度悬浮 */}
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
