/**
 * AirPaste Frontend Type Definitions — v1.2
 * 严格映射 API 总表（单一真相源）
 * 时间字段全部为 Unix timestamp (number) — §3
 */

// ============= 条目类型 =============

export type ItemType = 'text' | 'image' | 'file';
export type StorageType = 'memory' | 'disk';

/**
 * 剪贴板条目 - 严格映射后端 ItemDTO (API 总表 §3)
 * 时间字段为 Unix timestamp (number) — NOT ISO string
 */
export interface ClipboardItem {
  id: string;
  type: ItemType;
  title: string;
  size: number;
  mime_type: string;
  storage: StorageType;
  created_at: number;      // Unix timestamp (seconds)
  last_access_at: number;  // Unix timestamp (seconds)
  expires_at: number;      // Unix timestamp (seconds)
  content?: string;        // 仅文本条目

  // v1.2 new fields (all have safe defaults for old objects)
  extension?: string;           // e.g. "md", null for unknown
  is_pinned?: boolean;          // default false
  preview_supported?: boolean;  // derived, default false
  batch_id?: string;            // non-empty for folder-upload members
  relative_path?: string;       // relative path inside uploaded folder
  batch_display_name?: string;  // folder name
}

// ============= v1.2: System Status (API 总表 §5 — flat structure) =============

export interface SystemStatus {
  // Quota / usage
  memory_usage_mb: number;
  memory_limit_mb: number;
  disk_usage_bytes: number;
  disk_limit_bytes: number;
  // Item counts
  items_count: number;
  text_items_count: number;
  file_items_count: number;
  pinned_items_count: number;
  batch_items_count: number;
  // Lifecycle
  default_ttl_hours: number;
  cleanup_interval_minutes: number;
  // Upload config
  upload_chunk_size_mb: number;
  upload_session_ttl_minutes: number;
  max_parallel_uploads: number;
  large_file_threshold_mb: number;
  // Runtime
  server_started_at: number; // Unix timestamp
  now: number;               // Unix timestamp
}

// ============= v1.2: Preview (API 总表 §6) =============

/** 所有可能的预览类型 — 注意 archive_listing 不是 archive */
export type PreviewType = 'text' | 'image' | 'archive_listing' | 'unsupported';

export interface PreviewResponse {
  /** JSON field name is "type" — matches API spec §6 */
  type: PreviewType;
  supported: boolean;
  truncated: boolean;
  content?: string;
  image_url?: string;
  entries?: string[];
  reason?: string;
}

// ============= v1.2: Batch (API 总表 §4) =============

export interface BatchEntry {
  item_id: string;        // was "id" — now "item_id"
  name: string;           // was "title" — now "name"
  relative_path: string;
  size: number;           // bytes
  extension: string;
}

export interface BatchDetail {
  batch_id: string;
  display_name: string;
  file_count: number;
  total_size_bytes: number;
  created_at: number;     // Unix timestamp
  expires_at: number;     // Unix timestamp
  is_pinned: boolean;
  truncated: boolean;
  entries: BatchEntry[];
}

// ============= v1.2: Sort =============

export type SortBy = 'ttl_remaining' | 'size' | 'created_at';
export type SortOrder = 'asc' | 'desc';


// ============= 上传会话 =============

export interface UploadSession {
  upload_id: string;
  chunk_size: number;
  chunk_count: number;
}

// ============= 前端上传状态机 =============

export type UploadStatus = 'idle' | 'uploading' | 'completed' | 'failed' | 'aborted';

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

export type WSEventType = 'item_created' | 'item_deleted' | 'item_expired';

export interface WSEvent {
  type: WSEventType;
  data: { id: string };
}

// ============= API 错误 =============

export interface ApiError {
  error: string;
}

// ============= 错误消息映射 =============

export const ERROR_MESSAGES: Record<string, string> = {
  'content is required': '请输入内容',
  'invalid TTL format': 'TTL 格式无效，请使用如 1h, 30m, 24h 格式',
  'filename is required': '请选择文件',
  'size must be positive': '文件大小无效',
  'upload quota exceeded': '上传队列已满，请稍后再试',
  'upload session not found': '上传会话已过期，请重新上传',
  'chunk already uploaded': '分片已上传',
  'invalid chunk index': '分片索引无效',
  'item not found': '条目不存在',
  'file not found': '文件不存在',
  'item is not a file': '该条目不是文件',
  'disk quota exceeded': '服务器磁盘空间不足',
  'memory quota exceeded': '服务器内存不足',
};

export function getErrorMessage(error: string): string {
  if (ERROR_MESSAGES[error]) return ERROR_MESSAGES[error];
  for (const [key, value] of Object.entries(ERROR_MESSAGES)) {
    if (error.includes(key)) return value;
  }
  return error;
}
