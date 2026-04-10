// Package constants defines shared constants used across the application.
package constants

import "os"

const (
	// App metadata
	AppName    = "mini-diary"
	AppTitle   = "Mini Diary"
	AppVersion = "1.0.0"

	// File names and paths
	DiaryFileName = "mini-diary.txt"
	ConfigDirName = "Mini Diary"
	ExportFileName = "mini-diary-export.json"

	// Date formats
	DateKeyFormat     = "2006-01-02"
	DateUpdatedFormat = "Mon Jan 02 2006 15:04:05 GMT-0700"
	DateDisplayFormat = "Monday, January 2, 2006"

	// File permissions
	FilePermOwnerRW os.FileMode = 0600
	DirPermOwnerRWX os.FileMode = 0700

	// UI layout
	SidebarWidth      = 39
	SidebarWidthWide  = 45
	WideTerminalBreak = 120
	MinContentWidth   = 40
	MinTerminalWidth  = 60
	MinTerminalHeight = 15

	// Crypto
	PBKDF2Iterations = 500000
	PBKDF2KeyLen     = 64

	// Date bounds for go-to-date validation
	MinYear = 1970
	MaxYear = 2100

	// Status message durations
	StatusDuration      = 4 // seconds
	StatusErrorDuration = 5 // seconds
)
