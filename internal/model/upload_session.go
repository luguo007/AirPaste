package model

import "time"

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

	ReservedDiskSize int64

	// v1.2: optional batch fields for directory upload (method A)
	BatchID          string
	BatchDisplayName string
	RelativePath     string
}
