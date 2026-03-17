/**
 * UploadButton 组件
 * 文件上传按钮
 */

import { useRef } from 'react';
import { uploadFile, useActiveUploadsCount } from '../services/uploadService';
import { useStore } from '../store';

interface UploadButtonProps {
    className?: string;
}

export function UploadButton({ className = '' }: UploadButtonProps) {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const activeCount = useActiveUploadsCount();
    const maxParallelUploads = useStore((s) => s.maxParallelUploads);

    const handleClick = () => {
        if (activeCount >= maxParallelUploads) {
            alert('上传队列已满，请等待当前上传完成');
            return;
        }
        fileInputRef.current?.click();
    };

    const handleFileChange = async (e: React.ChangeEvent<HTMLInputElement>) => {
        const files = e.target.files;
        if (!files || files.length === 0) return;

        // 逐个上传文件
        for (const file of Array.from(files)) {
            await uploadFile(file);
        }

        // 清空 input 以便可以再次选择相同文件
        if (fileInputRef.current) {
            fileInputRef.current.value = '';
        }
    };

    return (
        <>
            <button
                className={`btn btn-secondary ${className}`}
                onClick={handleClick}
                disabled={activeCount >= maxParallelUploads}
            >
                📁 上传文件
            </button>
            <input
                ref={fileInputRef}
                type="file"
                multiple
                style={{ display: 'none' }}
                onChange={handleFileChange}
            />
        </>
    );
}
