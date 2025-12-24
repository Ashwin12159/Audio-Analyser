package constants

// HTTP Headers
const (
	HeaderContentType          = "Content-Type"
	ContentTypeApplicationJSON = "application/json"
)

// Default Values
const (
	DefaultServer = "uat"
	DefaultPort   = "8080"
)

// File Paths
const (
	PCAPDownloaderDir   = "PCAPDownloader"
	SingleServerLogFile = "single_server_logs.txt"
	AggregatedLogFile   = "aggregated_logs.txt"
	DownloadScript      = "./download_pcaps.sh"
)

// HTTP Status Messages
const (
	StatusHealthy            = "healthy"
	ErrorValidatingDateRange = "Error validating date range"
	ErrorInvalidServer       = "Invalid server"
	ErrorServerNotFound      = "server '%s' not found"
	ErrorCreateFile          = "Failed to create output file"
	ErrorWriteFile           = "Failed to write to output file"
	ErrorGetCurrentDir       = "Failed to get current directory"
	InternalServerError      = "Internal server error"
)

// Log Messages
const (
	LogNewRequestReceived    = "=== NEW HTTP REQUEST RECEIVED ==="
	LogRequestComplete       = "=== REQUEST PROCESSING COMPLETE ==="
	LogDateValidationPassed  = "Date validation passed"
	LogStartingPCAPDownload  = "Starting PCAP download script..."
	LogPCAPDownloadCompleted = "PCAP download script completed."
	LogAggregatedLogsWritten = "Aggregated logs written to PCAPDownloader/aggregated_logs.txt"
)

// API Documentation
const (
	ServiceName    = "Go HTTP Server"
	ServiceVersion = "1.0.0"
)
