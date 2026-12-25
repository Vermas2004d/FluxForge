package models

import "time"

type ScanResult struct {
	TotalFiles       int64
	TotalDirectories int64
	TotalBytes       int64
	TotalErrors      int64
	SkippedEntries   int64
	Duration         time.Duration
}
