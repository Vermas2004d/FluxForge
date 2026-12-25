package models

import "time"

type FileInfo struct {
	Path        string
	Name        string
	Size        int64
	Extension   string
	Permissions string
	FileType    string
	ModifiedAt  time.Time
}
