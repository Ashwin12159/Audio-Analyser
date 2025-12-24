package models

import "time"

type LogRequest struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Server    string `json:"server"`
}

type LogResponse struct {
	Files         []string `json:"files"`
	FilteredFiles []string `json:"filteredFiles"`
	Message       string   `json:"message"`
	ServerData    []FileInfo `json:"serverData,omitempty"`
}

type FileInfo struct {
	Name     string
	DateTime time.Time
}
type FileDetails struct {
    FileName     string `json:"fileName"`        // e.g., "capture_20251222_120000.gz"
    ServerOrigin string `json:"serverOrigin"`    // e.g., "uat-proxy1"
    ProxySource  string `json:"proxySource"`     // e.g., "proxy1"
    FullPath     string `json:"fullPath"`        // e.g., "uat-proxy1:/tcpdump/rotate/proxy1/capture_20251222_120000.gz"
    DateTime     string `json:"dateTime"`        // e.g., "2025-12-22 12:00:00"
    Size         string `json:"size,omitempty"`  // File size if available
}

type ServerResult struct {
	ServerName    string        `json:"serverName"`    // e.g., "uat-proxy1", "uat-proxy2"
    ServerHost    string        `json:"serverHost"`    // e.g., "54.159.106.24"
    ProxyName     string        `json:"proxyName"`     // e.g., "proxy1", "proxy2"
    Environment   string        `json:"environment"`   // e.g., "uat", "dev", "prod"
    LogsPath      string        `json:"logsPath"`      // e.g., "/tcpdump/rotate/proxy1/"
    Files         []FileDetails `json:"files"`         // Detailed file info
    FilteredFiles []FileDetails `json:"filteredFiles"` // Filtered with details
    Success       bool          `json:"success"`
    Error         string        `json:"error,omitempty"`
    FileCount     int           `json:"fileCount"`
    FetchTime     string        `json:"fetchTime"`     // How long it took
}