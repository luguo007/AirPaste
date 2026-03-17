/**
 * SystemStatusTab v1.2 — 扁平结构 (API 总表 §5)
 * 同时将 max_parallel_uploads 写入 store 供上传组件读取
 */

import { useState, useEffect, useCallback } from 'react';
import { getSystemStatus } from '../api/system';
import { useStore } from '../store';
import type { SystemStatus } from '../types';
import './SystemStatusTab.css';

function formatMB(mb: number): string {
    if (mb >= 1024) return `${(mb / 1024).toFixed(1)} GB`;
    return `${mb.toFixed(1)} MB`;
}

function formatBytes(b: number): string {
    if (b === 0) return '0 B';
    const k = 1024;
    const units = ['B', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(b) / Math.log(k));
    return `${(b / Math.pow(k, i)).toFixed(1)} ${units[i]}`;
}

function UsageBar({ usedMB, limitMB, label }: { usedMB: number; limitMB: number; label: string }) {
    const pct = limitMB > 0 ? Math.min(100, (usedMB / limitMB) * 100) : 0;
    const cls = pct > 85 ? 'danger' : pct > 60 ? 'warn' : 'ok';
    return (
        <div className="usage-bar-wrap">
            <div className="usage-bar-label">
                <span>{label}</span>
                <span>{formatMB(usedMB)} / {formatMB(limitMB)}</span>
            </div>
            <div className="usage-bar-track">
                <div className={`usage-bar-fill usage-bar-${cls}`} style={{ width: `${pct.toFixed(1)}%` }} />
            </div>
        </div>
    );
}

export function SystemStatusTab() {
    const [status, setStatus] = useState<SystemStatus | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const setMaxParallelUploads = useStore((s) => s.setMaxParallelUploads);

    const load = useCallback(async () => {
        setLoading(true);
        setError(null);
        try {
            const s = await getSystemStatus();
            setStatus(s);
            // Publish max_parallel_uploads to global store (issue #5)
            if (s.max_parallel_uploads > 0) {
                setMaxParallelUploads(s.max_parallel_uploads);
            }
        } catch (e) {
            setError(e instanceof Error ? e.message : '加载失败');
        } finally {
            setLoading(false);
        }
    }, [setMaxParallelUploads]);

    useEffect(() => { load(); }, [load]);

    if (loading && !status) return <div className="status-loading">⏳ 加载中…</div>;
    if (error) return (
        <div className="status-error">
            <span>⚠️ {error}</span>
            <button className="btn btn-sm" onClick={load}>重试</button>
        </div>
    );
    if (!status) return null;

    const startedDate = new Date(status.server_started_at * 1000);
    const nowDate = new Date(status.now * 1000);
    const uptimeSec = status.now - status.server_started_at;
    const uptimeText = uptimeSec < 3600
        ? `${Math.floor(uptimeSec / 60)}分钟`
        : uptimeSec < 86400
            ? `${(uptimeSec / 3600).toFixed(1)}小时`
            : `${(uptimeSec / 86400).toFixed(1)}天`;

    // Disk usage bar uses bytes directly
    const diskUsedMB = status.disk_usage_bytes / (1024 * 1024);
    const diskLimitMB = status.disk_limit_bytes / (1024 * 1024);

    return (
        <div className="system-status">
            <div className="status-header">
                <h2>系统状态</h2>
                <button className="btn btn-sm btn-ghost" onClick={load} title="刷新">🔄 刷新</button>
            </div>

            {/* 配额使用 */}
            <section className="status-card">
                <h3>📊 配额使用</h3>
                <UsageBar usedMB={status.memory_usage_mb} limitMB={status.memory_limit_mb} label="内存" />
                <UsageBar usedMB={diskUsedMB} limitMB={diskLimitMB} label="磁盘" />
                <div className="status-kv">
                    <span>大文件阈值</span>
                    <span>{formatMB(status.large_file_threshold_mb)}</span>
                </div>
            </section>

            {/* 条目统计 */}
            <section className="status-card">
                <h3>📋 条目统计</h3>
                <div className="status-grid">
                    <div className="stat-pill"><span className="stat-n">{status.items_count}</span><span>Total</span></div>
                    <div className="stat-pill"><span className="stat-n">{status.text_items_count}</span><span>文本</span></div>
                    <div className="stat-pill"><span className="stat-n">{status.file_items_count}</span><span>文件</span></div>
                    <div className="stat-pill"><span className="stat-n">{status.pinned_items_count}</span><span>📌 Pin</span></div>
                    <div className="stat-pill"><span className="stat-n">{status.batch_items_count}</span><span>批次</span></div>
                </div>
            </section>

            {/* 生命周期 */}
            <section className="status-card">
                <h3>⏱️ 生命周期</h3>
                <div className="status-kv">
                    <span>默认 TTL</span><span>{status.default_ttl_hours}h</span>
                </div>
                <div className="status-kv">
                    <span>清理间隔</span><span>{status.cleanup_interval_minutes}min</span>
                </div>
            </section>

            {/* 上传配置 */}
            <section className="status-card">
                <h3>⬆️ 上传配置</h3>
                <div className="status-kv">
                    <span>分片大小</span><span>{formatMB(status.upload_chunk_size_mb)}</span>
                </div>
                <div className="status-kv">
                    <span>会话 TTL</span><span>{status.upload_session_ttl_minutes}min</span>
                </div>
                <div className="status-kv">
                    <span>并发上传数</span><span>{status.max_parallel_uploads}</span>
                </div>
            </section>

            {/* 运行时 */}
            <section className="status-card">
                <h3>🖥️ 运行时</h3>
                <div className="status-kv">
                    <span>已运行</span><span>{uptimeText}</span>
                </div>
                <div className="status-kv">
                    <span>启动时间</span><span>{startedDate.toLocaleString()}</span>
                </div>
                <div className="status-kv">
                    <span>服务器时间</span><span>{nowDate.toLocaleString()}</span>
                </div>
                <div className="status-kv">
                    <span>磁盘用量</span><span>{formatBytes(status.disk_usage_bytes)}</span>
                </div>
            </section>
        </div>
    );
}
