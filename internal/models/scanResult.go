package models 

import "time"

type ScanResult struct {
	TotalFiles       int64
	TotalDirectories int64
	TotalBytes       int64
	FailedFiles      int64
	Duration         time.Duration
}
