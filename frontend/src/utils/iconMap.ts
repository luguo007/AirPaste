/**
 * iconMap — v1.2 File type icon mapping
 * Maps extension/MIME type to emoji icon
 */

/** Map of file extension → emoji icon */
const EXT_ICONS: Record<string, string> = {
    // Text
    txt: '📄', md: '📝', log: '📋', csv: '📊', tsv: '📊',
    // Code / Config
    json: '🗂️', yaml: '🗂️', yml: '🗂️', toml: '🗂️', ini: '⚙️',
    xml: '🗂️', html: '🌐', htm: '🌐', css: '🎨', js: '📜',
    ts: '📜', jsx: '📜', tsx: '📜', py: '🐍', go: '🦫',
    rs: '⚙️', java: '☕', c: '⚙️', cpp: '⚙️', h: '📎',
    // Images
    png: '🖼️', jpg: '🖼️', jpeg: '🖼️', gif: '🖼️', webp: '🖼️',
    svg: '🖼️', ico: '🖼️', bmp: '🖼️',
    // Archives
    zip: '🗜️', tar: '🗜️', gz: '🗜️', bz2: '🗜️', rar: '🗜️', '7z': '🗜️',
    // Documents
    pdf: '📕', doc: '📃', docx: '📃', xls: '📊', xlsx: '📊',
    ppt: '📊', pptx: '📊', odt: '📃',
    // Media
    mp3: '🎵', wav: '🎵', flac: '🎵', mp4: '🎬', avi: '🎬',
    mov: '🎬', mkv: '🎬',
    // Misc
    sh: '⚙️', bat: '⚙️', exe: '💿', dmg: '💿', iso: '💿',
};

const MIME_ICONS: Record<string, string> = {
    'text/plain': '📄',
    'text/html': '🌐',
    'text/css': '🎨',
    'text/csv': '📊',
    'application/json': '🗂️',
    'application/yaml': '🗂️',
    'application/pdf': '📕',
    'application/zip': '🗜️',
    'application/x-tar': '🗜️',
    'application/gzip': '🗜️',
    'image/': '🖼️',
    'audio/': '🎵',
    'video/': '🎬',
};

/**
 * Get a display icon emoji for a clipboard item.
 * Priority: extension → MIME prefix → type fallback
 */
export function getFileIcon(
    itemType: string,
    extension?: string,
    mimeType?: string
): string {
    if (itemType === 'text') return '📄';

    // Try extension first
    if (extension) {
        const icon = EXT_ICONS[extension.toLowerCase()];
        if (icon) return icon;
    }

    // Try MIME type (exact then prefix)
    if (mimeType) {
        const exactIcon = MIME_ICONS[mimeType];
        if (exactIcon) return exactIcon;

        const prefix = Object.keys(MIME_ICONS).find(
            (k) => k.endsWith('/') && mimeType.startsWith(k)
        );
        if (prefix) return MIME_ICONS[prefix];
    }

    // Type fallback
    if (itemType === 'image') return '🖼️';
    return '📁';
}

/**
 * Get a human-readable label for a file extension / mime type
 */
export function getFileTypeLabel(extension?: string, mimeType?: string): string {
    if (extension) return extension.toUpperCase();
    if (mimeType) {
        const parts = mimeType.split('/');
        return parts[1]?.toUpperCase() ?? mimeType;
    }
    return 'FILE';
}
