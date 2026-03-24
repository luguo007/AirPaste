/**
 * FolderUploadButton — v1.2 Directory upload (method A: batch)
 * Selects all files in a folder and uploads them as a batch
 */

import { useRef, useState } from 'react';
import { initUpload, uploadChunk, completeUpload, abortUpload } from '../api/upload';
import { fetchItems } from '../services/itemService';
import { useStore } from '../store';
import './FolderUploadButton.css';

function generateBatchId(): string {
    return `batch_${Date.now()}_${Math.random().toString(36).slice(2, 7)}`;
}

export function FolderUploadButton() {
    const inputRef = useRef<HTMLInputElement>(null);
    const [busy, setBusy] = useState(false);
    const { addNotification } = useStore();

    const handleFiles = async (files: File[]) => {
        if (!files.length) return;
        // files 是普通数组，不会受 input reset 影响

        // Determine folder name from common path prefix
        const firstPath: string = (files[0] as File & { webkitRelativePath: string }).webkitRelativePath;
        const folderName = (firstPath && firstPath.split('/')[0]) || '文件夹批次';
        // console.log(`[FolderUpload] 📂 "${folderName}"，共 ${files.length} 个文件`);
        const batchId = generateBatchId();

        setBusy(true);
        let uploadedCount = 0;
        let failedCount = 0;

        const errors: string[] = [];

        for (let fi = 0; fi < files.length; fi++) {
            const file = files[fi];
            const relPath: string = (file as File & { webkitRelativePath: string }).webkitRelativePath || file.name;

            // console.log(`[FolderUpload] ▶️ [${fi}]: ${relPath} (${file.size}B)`);

            // 跳过 size=0 的文件（空文件后端会拒绝 size<=0）
            if (file.size === 0) {
                console.warn(`[FolderUpload] Skipping empty file: ${relPath}`);
                failedCount++;
                errors.push(`${file.name}: 空文件跳过`);
                continue;
            }

            let session;
            try {
                session = await initUpload(file.name, file.size, file.type || 'application/octet-stream', batchId, folderName, relPath);
            } catch (e) {
                const msg = e instanceof Error ? e.message : String(e);
                console.error(`[FolderUpload] ❌ initUpload failed for ${relPath}:`, msg);
                errors.push(`${file.name}: ${msg}`);
                failedCount++;
                continue;
            }

            // Upload chunks
            let ok = true;
            for (let i = 0; i < session.chunk_count; i++) {
                const start = i * session.chunk_size;
                const chunk = file.slice(start, start + session.chunk_size);
                try {
                    await uploadChunk(session.upload_id, i, chunk);
                } catch (e) {
                    const msg = e instanceof Error ? e.message : String(e);
                    console.error(`[FolderUpload] ❌ chunk failed for ${relPath} #${i}:`, msg);
                    ok = false;
                    break;
                }
            }

            if (!ok) {
                await abortUpload(session.upload_id).catch(() => {});
                errors.push(`${file.name}: 分片上传失败`);
                failedCount++;
                continue;
            }

            try {
                await completeUpload(session.upload_id);
                uploadedCount++;
            } catch (e) {
                const msg = e instanceof Error ? e.message : String(e);
                console.error(`[FolderUpload] ❌ complete failed for ${relPath}:`, msg);
                errors.push(`${file.name}: ${msg}`);
                failedCount++;
            }


        }

        setBusy(false);
        await fetchItems();

        if (failedCount === 0) {
            addNotification('success', `📦 批量上传完成：${uploadedCount} 个文件（批次：${folderName}）`);
        } else if (uploadedCount === 0) {
            const firstErr = errors[0] || '未知错误';
            addNotification('error', `📦 批量上传全部失败（${failedCount} 个）：${firstErr}`);
        } else {
            const firstErr = errors[0] ? `（首个失败原因：${errors[0]}）` : '';
            addNotification('info', `📦 批量上传：${uploadedCount} 成功，${failedCount} 失败${firstErr}`);
        }
    };

    return (
        <>
            <input
                ref={inputRef}
                type="file"
                // @ts-ignore — webkitdirectory is not in standard TS defs
                webkitdirectory="true"
                multiple
                style={{ display: 'none' }}
                onChange={(e) => {
                    if (e.target.files && e.target.files.length > 0) {
                        // 关键：先转为普通数组再 reset input。
                        // 若先 reset，Chrome 会使 FileList 失效，导致 files[1] 等访问返回 undefined。
                        const fileArray = Array.from(e.target.files);
                        e.target.value = '';
                        handleFiles(fileArray);
                    }
                }}
            />
            <button
                className={`btn btn-secondary folder-upload-btn ${busy ? 'busy' : ''}`}
                onClick={() => inputRef.current?.click()}
                disabled={busy}
                title="上传整个文件夹（批次上传）"
            >
                {busy ? '⏳ 上传中…' : '📂 上传文件夹'}
            </button>
        </>
    );
}
