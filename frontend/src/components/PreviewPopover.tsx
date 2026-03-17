/**
 * PreviewPopover v1.2 — hover 防抖 + 内存缓存 + AbortController + 全局并发上限
 * - debounce 350ms
 * - 全局最多 3 个并发 preview 请求
 * - 离开时取消进行中的请求 (AbortController)
 */

import { useState, useRef, useCallback, useEffect } from 'react';
import { getPreview } from '../api/preview';
import type { ClipboardItem, PreviewResponse } from '../types';
import './PreviewPopover.css';

const DEBOUNCE_MS = 350;
const MAX_CONCURRENT = 3;

// ── Module-level shared state ──────────────────────────────────────────────
const CACHE = new Map<string, PreviewResponse>();
let activeCount = 0;

// ──────────────────────────────────────────────────────────────────────────

interface PreviewPopoverProps {
    item: ClipboardItem;
    children: React.ReactNode;
}

export function PreviewPopover({ item, children }: PreviewPopoverProps) {
    const [open, setOpen] = useState(false);
    const [preview, setPreview] = useState<PreviewResponse | null>(null);
    const [loading, setLoading] = useState(false);
    const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
    const abortRef = useRef<AbortController | null>(null);

    const loadPreview = useCallback(async () => {
        // Cache hit — no network needed
        if (CACHE.has(item.id)) {
            setPreview(CACHE.get(item.id)!);
            setOpen(true);
            return;
        }

        // Concurrency guard
        if (activeCount >= MAX_CONCURRENT) {
            // Already at limit, silently skip — popover stays closed
            return;
        }

        const ctrl = new AbortController();
        abortRef.current = ctrl;
        activeCount++;

        setLoading(true);
        setOpen(true);
        try {
            const p = await getPreview(item.id, ctrl.signal);
            if (!ctrl.signal.aborted) {
                CACHE.set(item.id, p);
                setPreview(p);
            }
        } catch (e) {
            if (!ctrl.signal.aborted) {
                setPreview({ type: 'unsupported', supported: false, truncated: false, reason: '加载失败' });
            }
        } finally {
            activeCount--;
            if (!ctrl.signal.aborted) {
                setLoading(false);
            }
        }
    }, [item.id]);

    const onEnter = useCallback(() => {
        if (!item.preview_supported) return;
        timerRef.current = setTimeout(loadPreview, DEBOUNCE_MS);
    }, [item.preview_supported, loadPreview]);

    const onLeave = useCallback(() => {
        // Cancel debounce timer
        if (timerRef.current) {
            clearTimeout(timerRef.current);
            timerRef.current = null;
        }
        // Abort in-flight request
        if (abortRef.current) {
            abortRef.current.abort();
            abortRef.current = null;
        }
        setOpen(false);
        setPreview(null);
        setLoading(false);
    }, []);

    useEffect(() => () => {
        if (timerRef.current) clearTimeout(timerRef.current);
        if (abortRef.current) abortRef.current.abort();
    }, []);

    return (
        <div className="preview-wrap" onMouseEnter={onEnter} onMouseLeave={onLeave}>
            {children}
            {open && (
                <div className="preview-popover">
                    {loading && <div className="preview-loading">⏳ 加载预览…</div>}
                    {!loading && preview && <PreviewContent preview={preview} item={item} />}
                </div>
            )}
        </div>
    );
}

function PreviewContent({ preview, item }: { preview: PreviewResponse; item: ClipboardItem }) {
    if (!preview.supported || preview.type === 'unsupported') {
        return <div className="preview-unsupported">🚫 {preview.reason ?? '不支持预览'}</div>;
    }

    if (preview.type === 'image') {
        return (
            <div className="preview-image">
                <img src={preview.image_url} alt={item.title} />
            </div>
        );
    }

    if (preview.type === 'archive_listing') {
        return (
            <div className="preview-archive">
                <div className="preview-entries-header">
                    📁 {item.title} ({preview.entries?.length ?? 0} 个文件{preview.truncated ? '…' : ''})
                </div>
                <ul className="preview-entries">
                    {preview.entries?.slice(0, 20).map((e) => <li key={e}>{e}</li>)}
                    {preview.truncated && <li className="preview-more">…更多文件</li>}
                </ul>
            </div>
        );
    }

    // text
    return (
        <div className="preview-text">
            <pre>{preview.content}</pre>
            {preview.truncated && <div className="preview-truncated">…（已截断，显示前 20KB）</div>}
        </div>
    );
}
