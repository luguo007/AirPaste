---
name: "go-project-scaffold"
description: "Generates Go project structure following AirPaste conventions. Invoke when initializing Go project or creating new packages/modules."
---

# Go Project Scaffold

This skill generates Go project structure following AirPaste's design conventions.

## When to Use

- Initializing a new Go project from scratch
- Creating new packages in `internal/` directory
- Setting up project directory structure
- Generating interface definitions and model structures

## Project Structure

```
airpaste/
├── cmd/
│   └── airpaste/
│       └── main.go
├── internal/
│   ├── config/
│   ├── server/
│   ├── clipboard/
│   ├── upload/
│   ├── storage/
│   ├── cleanup/
│   └── model/
├── pkg/
│   └── utils/
├── web/
├── data/
├── go.mod
└── go.sum
```

## Core Interfaces to Generate

### ClipboardManager
```go
type ClipboardManager interface {
    CreateText(content string, ttl time.Duration) (*ClipboardItem, error)
    CreateFromUpload(uploadID string, ttl time.Duration) (*ClipboardItem, error)
    List() ([]*ClipboardItem, error)
    Get(id string) (*ClipboardItem, error)
    Delete(id string) error
}
```

### UploadManager
```go
type UploadManager interface {
    InitUpload(filename string, size int64, mime string) (*UploadSession, error)
    UploadChunk(uploadID string, index int, r io.Reader) error
    CompleteUpload(uploadID string) error
    AbortUpload(uploadID string) error
    GetSession(uploadID string) (*UploadSession, error)
}
```

### Storage
```go
type Storage interface {
    SaveStream(id string, r io.Reader) error
    OpenStream(id string) (io.ReadCloser, error)
    Delete(id string) error
    Exists(id string) bool
    Size(id string) (int64, error)
}
```

### QuotaManager
```go
type QuotaManager interface {
    CanAllocateMemory(size int64) bool
    CanAllocateDisk(size int64) bool
    ReserveMemory(size int64)
    ReleaseMemory(size int64)
    ReserveDisk(size int64)
    ReleaseDisk(size int64)
    MemoryUsage() int64
    DiskUsage() int64
}
```

### CleanupScheduler
```go
type CleanupScheduler interface {
    Start(ctx context.Context) error
    Stop() error
    RunOnce() error
}
```

### ConfigProvider
```go
type ConfigProvider interface {
    MaxMemoryBytes() int64
    MaxDiskBytes() int64
    LargeFileThreshold() int64
    DefaultTTL() time.Duration
    CleanupInterval() time.Duration
}
```

## Core Models

### ClipboardItem
```go
type ItemType string

const (
    TypeText  ItemType = "text"
    TypeImage ItemType = "image"
    TypeFile  ItemType = "file"
)

type StorageType string

const (
    StorageMemory StorageType = "memory"
    StorageDisk   StorageType = "disk"
)

type ClipboardItem struct {
    ID           string
    Type         ItemType
    Title        string
    Content      string
    FilePath     string
    Size         int64
    MIMEType     string
    Storage      StorageType
    CreatedAt    time.Time
    LastAccessAt time.Time
    ExpiresAt    time.Time
}
```

### UploadSession
```go
type UploadSession struct {
    UploadID   string
    Filename   string
    TotalSize  int64
    ChunkSize  int64
    ChunkCount int
    Uploaded   []bool
    TempDir    string
    MIMEType   string
    CreatedAt  time.Time
    ExpiresAt  time.Time
}
```

### Config
```go
type Config struct {
    MaxMemoryBytes     int64
    MaxDiskBytes       int64
    LargeFileThreshold int64
    DefaultTTL         time.Duration
    CleanupInterval    time.Duration
}
```

## Implementation Rules

1. **No large objects in memory**: Any data >100MB must use streaming I/O
2. **No []byte caching**: Use io.Reader/io.Writer instead
3. **TTL enforcement**: All objects must have TTL and be cleaned up
4. **Zero garbage**: Startup clears cache directory
5. **Interface-first**: Define interfaces before implementations
6. **Separation of concerns**: HTTP layer, business logic, and storage are separate

## Usage Steps

1. Ask user what they want to generate (full project, specific package, or interface)
2. Create appropriate directory structure
3. Generate Go files with proper package declarations
4. Initialize go.mod if needed
5. Create placeholder implementations with TODO comments
