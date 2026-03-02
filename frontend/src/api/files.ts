/**
 * 文件下载 API
 * 使用浏览器原生下载，不走 fetch + Blob
 */

/**
 * 触发文件下载
 * GET /api/files/{id}/download
 * 使用浏览器原生下载，不显示进度条
 */
export function downloadFile(itemId: string, filename: string): void {
    const link = document.createElement('a');
    link.href = `/api/files/${itemId}/download`;
    link.download = filename;
    link.style.display = 'none';
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
}

/**
 * 获取文件下载 URL
 */
export function getFileDownloadUrl(itemId: string): string {
    return `/api/files/${itemId}/download`;
}
