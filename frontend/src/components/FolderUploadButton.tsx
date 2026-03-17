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

    const handleFiles = async (files: FileList) => {
        if (!files.length) return;

        // Determine folder name from common path prefix
        const firstPath: string = (files[0] as File & { webkitRelativePath: string }).webkitRelativePath;
        const folderName = (firstPath && firstPath.split('/')[0]) || '文件夹批次';
        const batchId = generateBatchId();

        setBusy(true);
        let uploadedCount = 0;
        let failedCount = 0;

        for (let fi = 0; fi < files.length; fi++) {
            const file = files[fi];
            const relPath: string = (file as File & { webkitRelativePath: string }).webkitRelativePath || file.name;

            let session;
            try {
                session = await initUpload(file.name, file.size, file.type || 'application/octet-stream', batchId, folderName, relPath);
            } catch (e) {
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
                } catch {
                    ok = false;
                    break;
                }
            }

            if (!ok) {
                await abortUpload(session.upload_id).catch(() => {});
                failedCount++;
                continue;
            }

            try {
                await completeUpload(session.upload_id);
                uploadedCount++;
            } catch {
                failedCount++;
            }
        }

        setBusy(false);
        await fetchItems();

        if (failedCount === 0) {
            addNotification('success', `📦 批量上传完成：${uploadedCount} 个文件（批次：${folderName}）`);
        } else {
            addNotification('info', `📦 批量上传：${uploadedCount} 成功，${failedCount} 失败`);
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
                    if (e.target.files) handleFiles(e.target.files);
                    e.target.value = '';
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
