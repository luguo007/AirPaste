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
}
