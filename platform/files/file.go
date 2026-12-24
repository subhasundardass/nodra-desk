package files

import "time"

type File struct {
	Name              string
	FileName          string
	StorageKey        string
	StorageBackend    string
	MIMEType          string
	Size              int64
	Checksum          string
	Private           bool
	Owner             string
	AttachedToDocType string
	AttachedToName    string
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type UploadInput struct {
	FileName          string
	Owner             string
	Public            bool
	AttachedToDocType string
	AttachedToName    string
	ContentType       string
}
