/**
 * AirPaste Frontend Type Definitions
 * 所有类型严格映射后端 API 返回结构
 */

// ============= 条目类型 =============

export type ItemType = 'text' | 'image' | 'file';
export type StorageType = 'memory' | 'disk';

/**
 * 剪贴板条目 - 严格映射后端 ClipboardItem
 */
export interface ClipboardItem {
  id: string;
  type: ItemType;
  title: string;
  size: number;
  mime_type: string;
  storage: StorageType;
  created_at: string;      // ISO 8601
  last_access_at: string;  // ISO 8601
  expires_at: string;      // ISO 8601
  content?: string;        // 仅创建文本时返回
}

// ============= 上传会话 =============

/**
 * 上传会话 - 后端 /api/upload/init 返回
 */
export interface UploadSession {
  upload_id: string;
  chunk_size: number;
  chunk_count: number;
}

// ============= 前端上传状态机 =============

/**
 * 上传状态 - 前端状态机定义
 * idle → uploading → completed
 *                  ↘ failed
 *                  ↘ aborted
 */
export type UploadStatus = 'idle' | 'uploading' | 'completed' | 'failed' | 'aborted';

/**
 * 上传任务 - 前端状态追踪
 */
export interface UploadTask {
  uploadId: string;
  filename: string;
  totalSize: number;
  chunkSize: number;
  chunkCount: number;
  completedChunks: number;
  status: UploadStatus;
  error?: string;
}

// ============= WebSocket =============

/**
 * WebSocket 事件类型
 */
export type WSEventType = 'item_created' | 'item_deleted' | 'item_expired';

/**
 * WebSocket 事件结构
 */
export interface WSEvent {
  type: WSEventType;
  data: { id: string };
}

// ============= API 错误 =============

/**
 * API 错误响应
 */
export interface ApiError {
  error: string;
}

// ============= 错误消息映射 =============

export const ERROR_MESSAGES: Record<string, string> = {
  // 通用错误
  'content is required': '请输入内容',
  'invalid TTL format': 'TTL 格式无效，请使用如 1h, 30m, 24h 格式',
  
  // 上传错误
  'filename is required': '请选择文件',
  'size must be positive': '文件大小无效',
  'upload quota exceeded': '上传队列已满，请稍后再试',
  'upload session not found': '上传会话已过期，请重新上传',
  'chunk already uploaded': '分片已上传',
  'invalid chunk index': '分片索引无效',
  
  // 下载错误
  'item not found': '条目不存在',
  'file not found': '文件不存在',
  'item is not a file': '该条目不是文件',
  
  // 配额错误
  'disk quota exceeded': '服务器磁盘空间不足',
  'memory quota exceeded': '服务器内存不足'
};

/**
 * 获取友好错误消息
 */
export function getErrorMessage(error: string): string {
  // 精确匹配
  if (ERROR_MESSAGES[error]) {
    return ERROR_MESSAGES[error];
  }
  
  // 模糊匹配
  for (const [key, value] of Object.entries(ERROR_MESSAGES)) {
    if (error.includes(key)) {
      return value;
    }
  }
  
  return error; // 返回原始错误
}
