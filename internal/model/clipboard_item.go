package model

import "time"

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

	// v1.2 new fields — all have safe zero values for historical objects
	IsPinned         bool
	Extension        string // file extension without dot, e.g. "md"
	BatchID          string // non-empty for folder-upload batch members
	RelativePath     string // relative path within the uploaded directory
	BatchDisplayName string // display name of the batch (folder name)
}
