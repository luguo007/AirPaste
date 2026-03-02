/**
 * UploadProgress 组件
 * 显示上传进度
 */

import { useUploads, getUploadProgress, cancelUpload } from '../services/uploadService';
import './UploadProgress.css';

export function UploadProgress() {
    const uploads = useUploads();

    // 只显示进行中或刚完成的上传
    const visibleUploads = uploads.filter(
        (u) => u.status === 'uploading' || u.status === 'completed' || u.status === 'failed'
    );

    if (visibleUploads.length === 0) {
        return null;
    }

    return (
        <div className="upload-progress-container">
            {visibleUploads.map((upload) => {
                const progress = getUploadProgress(upload);

                return (
                    <div key={upload.uploadId} className={`upload-item upload-${upload.status}`}>
                        <div className="upload-info">
                            <span className="upload-icon">
                                {upload.status === 'uploading' && '🔼'}
                                {upload.status === 'completed' && '✅'}
                                {upload.status === 'failed' && '❌'}
                            </span>
                            <span className="upload-filename">{upload.filename}</span>
                            <span className="upload-percent">{progress}%</span>
                        </div>

                        <div className="upload-bar">
                            <div
                                className="upload-bar-fill"
                                style={{ width: `${progress}%` }}
                            />
                        </div>

                        {upload.status === 'uploading' && (
                            <button
                                className="upload-cancel"
                                onClick={() => cancelUpload(upload.uploadId)}
                                title="取消上传"
                            >
                                ✕
                            </button>
                        )}

                        {upload.status === 'failed' && upload.error && (
                            <div className="upload-error">{upload.error}</div>
                        )}
                    </div>
                );
            })}
        </div>
    );
}
