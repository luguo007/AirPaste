---
name: "react-component-generator"
description: "Generates React + TypeScript components for AirPaste frontend. Invoke when creating UI components for clipboard, upload, or file management features."
---

# React Component Generator

This skill generates React + TypeScript components following AirPaste's frontend conventions.

## When to Use

- Creating new UI components for the AirPaste web interface
- Setting up component structure for clipboard items, upload forms, or file lists
- Generating TypeScript interfaces for component props
- Creating components with proper error handling and loading states

## Tech Stack

- React 18
- TypeScript
- Vite
- Native CSS or TailwindCSS (user choice)

## Component Structure

```typescript
import React, { useState, useEffect } from 'react';

interface ComponentProps {
  // props definition
}

export const ComponentName: React.FC<ComponentProps> = ({ prop1, prop2 }) => {
  const [state, setState] = useState(initialValue);
  
  useEffect(() => {
    // side effects
  }, [dependencies]);

  const handleAction = () => {
    // event handlers
  };

  return (
    <div className="component-container">
      {/* JSX */}
    </div>
  );
};

export default ComponentName;
```

## Core Components for AirPaste

### ClipboardItem Component
Displays a single clipboard item (text, image, or file).

Props:
- `item`: ClipboardItem data
- `onCopy`: Handler for copying text
- `onDownload`: Handler for downloading files
- `onDelete`: Handler for deleting items

### ClipboardList Component
Displays list of all clipboard items with pagination.

Props:
- `items`: Array of ClipboardItem
- `page`: Current page number
- `pageSize`: Items per page
- `onPageChange`: Handler for page changes
- `onRefresh`: Handler for refreshing the list

### UploadForm Component
Form for uploading files and text.

Props:
- `onUpload`: Handler for upload submission
- `isUploading`: Upload progress state
- `uploadProgress`: Upload progress percentage

### ChunkUploadProgress Component
Displays progress for chunked file uploads.

Props:
- `uploadId`: Upload session ID
- `progress`: Upload progress (0-100)
- `onCancel`: Handler for canceling upload

### FilePreview Component
Preview for images and files.

Props:
- `item`: ClipboardItem data
- `onOpen`: Handler for opening/previewing

## API Integration Patterns

### Fetching Items
```typescript
const fetchItems = async (page: number, pageSize: number) => {
  const response = await fetch(`/api/items?page=${page}&page_size=${pageSize}`);
  if (!response.ok) throw new Error('Failed to fetch items');
  return response.json();
};
```

### Uploading Text
```typescript
const uploadText = async (content: string, ttl: number) => {
  const response = await fetch('/api/items', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ type: 'text', content, ttl }),
  });
  if (!response.ok) throw new Error('Failed to upload text');
  return response.json();
};
```

### Chunked File Upload
```typescript
const initUpload = async (filename: string, size: number, mime: string) => {
  const response = await fetch('/api/upload/init', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ filename, size, mime }),
  });
  return response.json();
};

const uploadChunk = async (uploadId: string, index: number, chunk: Blob) => {
  const formData = new FormData();
  formData.append('chunk', chunk);
  formData.append('index', index.toString());
  
  const response = await fetch(`/api/upload/chunk?upload_id=${uploadId}`, {
    method: 'POST',
    body: formData,
  });
  if (!response.ok) throw new Error('Failed to upload chunk');
};

const completeUpload = async (uploadId: string, ttl: number) => {
  const response = await fetch('/api/upload/complete', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ upload_id: uploadId, ttl }),
  });
  if (!response.ok) throw new Error('Failed to complete upload');
  return response.json();
};
```

### Downloading Files
```typescript
const downloadFile = async (id: string, filename: string) => {
  const response = await fetch(`/api/files/${id}/download`);
  if (!response.ok) throw new Error('Failed to download file');
  
  const blob = await response.blob();
  const url = window.URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.click();
  window.URL.revokeObjectURL(url);
};
```

## Error Handling Pattern

```typescript
const [error, setError] = useState<string | null>(null);

const handleAction = async () => {
  try {
    setError(null);
    // async operation
  } catch (err) {
    setError(err instanceof Error ? err.message : 'An error occurred');
  }
};
```

## Loading State Pattern

```typescript
const [loading, setLoading] = useState(false);

const handleAction = async () => {
  setLoading(true);
  try {
    // async operation
  } finally {
    setLoading(false);
  }
};
```

## CSS Styling Options

### Native CSS
```css
.component-container {
  padding: 1rem;
  border: 1px solid #e0e0e0;
  border-radius: 4px;
}
```

### TailwindCSS
```tsx
<div className="p-4 border border-gray-200 rounded">
  {/* content */}
</div>
```

## Usage Steps

1. Ask user which component they want to create
2. Determine component props and state requirements
3. Generate TypeScript interface for props
4. Create component with proper React patterns
5. Add error handling and loading states
6. Include API integration code if needed
7. Generate CSS/Tailwind classes based on user preference
