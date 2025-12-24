package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"time"

	"github.com/ashwinm/go-http-server/internal/config"
	"github.com/ashwinm/go-http-server/internal/constants"
	"github.com/ashwinm/go-http-server/internal/models"
	"github.com/ashwinm/go-http-server/internal/service"
)

type LogHandler struct {
	fileServices   map[string]*service.FileService
	serverRegistry *config.ServerRegistry
}

func NewLogHandler(fileServices map[string]*service.FileService, serverRegistry *config.ServerRegistry) *LogHandler {
	return &LogHandler{
		fileServices:   fileServices,
		serverRegistry: serverRegistry,
	}
}

func (h *LogHandler) HandleLogs(w http.ResponseWriter, r *http.Request) {
	fmt.Println(constants.LogNewRequestReceived)

	// Parse query parameters
	startDateTime := r.URL.Query().Get("startTime")
	endDateTime := r.URL.Query().Get("endTime")
	server := r.URL.Query().Get("server")
	fileName := r.URL.Query().Get("fileName")

	if server == "" {
		server = constants.DefaultServer // default to UAT
	}

	fmt.Printf("Request parameters: startTime=%s, endTime=%s, server=%s\n", startDateTime, endDateTime, server)

	// Validate date range
	err := ValidateDateRange(startDateTime, endDateTime)
	if err != nil {
		fmt.Printf("Date validation failed: %v\n", err)
		h.sendErrorResponse(w, http.StatusBadRequest, constants.ErrorValidatingDateRange, err)
		return
	}
	fmt.Println(constants.LogDateValidationPassed)

	// Check if it's a server group (like "uat" which might have multiple proxies)
	servers := h.serverRegistry.GetServerGroup(server)

	if len(servers) == 1 {
		// Single server request - use existing logic
		fmt.Printf("Single server request: %s\n", servers[0])
		fileService, err := h.getFileService(servers[0])
		if err != nil {
			h.sendErrorResponse(w, http.StatusBadRequest, constants.ErrorInvalidServer, err)
			return
		}
		h.handleServerLogs(w, servers[0], fileService, startDateTime, endDateTime, fileName)
	} else if len(servers) > 1 {
		// Multi-server request - aggregate responses from all servers
		fmt.Printf("Multi-server request detected. Servers: %v\n", servers)
		h.handleMultiServerLogs(w, servers, startDateTime, endDateTime, fileName)
	} else {
		// Server not found
		h.sendErrorResponse(w, http.StatusBadRequest, constants.ErrorInvalidServer, fmt.Errorf(constants.ErrorServerNotFound, server))
	}

	fmt.Println(constants.LogRequestComplete)
}

func (h *LogHandler) handleUATLogs(w http.ResponseWriter, startTime, endTime string) {
	fmt.Println("Fetching logs from UAT server for the given date range")

	fileService, err := h.getFileService("uat")
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, "UAT service not available", err)
		return
	}

	response, err := fileService.GetPCAPFiles(startTime, endTime)
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch PCAP files", err)
		return
	}

	h.sendSuccessResponse(w, response)
}

func (h *LogHandler) handleServerLogs(w http.ResponseWriter, serverName string, fileService *service.FileService, startTime, endTime string, fileName string) {
	fmt.Printf("Fetching logs from %s server for the given date range\n", serverName)

	response, err := fileService.GetPCAPFiles(startTime, endTime)
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to fetch PCAP files from %s", serverName), err)
		return
	}

	// Get current working directory to ensure we create files in the right location
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to get current directory", err)
		return
	}

	// Create file with absolute path
	filePath := fmt.Sprintf("%s/%s/%s", currentDir, constants.PCAPDownloaderDir, constants.SingleServerLogFile)
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		h.sendErrorResponse(w, http.StatusInternalServerError, constants.ErrorCreateFile, err)
		return
	}
	defer file.Close()

	for _, line := range response.FilteredFiles {
		// For single server, prefix with proxy info like multi-server format
		var serverInfo *config.ServerInfo
		var exists bool
		if serverInfo, exists = h.serverRegistry.GetAllServers()[serverName]; exists {
			prefixedLine := fmt.Sprintf("[%s-%s]%s", serverInfo.Environment, serverInfo.ProxyName, line)
			_, err := file.WriteString(prefixedLine + "\n")
			if err != nil {
				fmt.Printf("Error writing to file: %v\n", err)
				h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to write to output file", err)
				return
			}
		} else {
			// Fallback to plain format if server info not found
			_, err := file.WriteString(line + "\n")
			if err != nil {
				fmt.Printf("Error writing to file: %v\n", err)
				h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to write to output file", err)
				return
			}
		}
	}
	// run ./PCAPDownloader/download_pcaps.sh asynchronously
	// For single server, don't pass environment so script uses single-server mode
	h.runPCAPDownloadScript("", fileName)

	h.sendSuccessResponse(w, response)
}

func (h *LogHandler) handleMultiServerLogs(w http.ResponseWriter, servers []string, startTime, endTime string, fileName string) {
	fmt.Printf("Handling multi-server request for %d servers\n", len(servers))

	var aggregatedFiles []string
	var aggregatedFilteredFiles []string
	successCount := 0

	// Fetch from each server
	for _, serverKey := range servers {
		fmt.Printf("Fetching from server: %s\n", serverKey)

		serverInfo, exists := h.serverRegistry.GetAllServers()[serverKey]
		if !exists {
			fmt.Printf("Server %s not found in registry\n", serverKey)
			continue
		}

		fileService, err := h.getFileService(serverKey)
		if err != nil {
			fmt.Printf("File service not found for %s: %v\n", serverKey, err)
			continue
		}

		// Fetch files from this server
		response, err := fileService.GetPCAPFiles(startTime, endTime)
		if err != nil {
			fmt.Printf("Error fetching from %s: %v\n", serverKey, err)
			continue
		}

		// Add to aggregated results with server prefix
		for _, file := range response.Files {
			aggregatedFiles = append(aggregatedFiles, fmt.Sprintf("[%s-%s]%s", serverInfo.Environment, serverInfo.ProxyName, file))
		}

		for _, file := range response.FilteredFiles {
			aggregatedFilteredFiles = append(aggregatedFilteredFiles, fmt.Sprintf("[%s-%s]%s", serverInfo.Environment, serverInfo.ProxyName, file))
		}

		successCount++
		fmt.Printf("Successfully fetched %d files from %s\n", len(response.FilteredFiles), serverKey)
	}

	// Create aggregated response
	message := fmt.Sprintf("Successfully fetched data from %d/%d servers. Total filtered files: %d",
		successCount, len(servers), len(aggregatedFilteredFiles))

	aggregatedResponse := &models.LogResponse{
		Files:         aggregatedFiles,
		FilteredFiles: aggregatedFilteredFiles,
		Message:       message,
		ServerData:    []models.FileInfo{}, // Simple for now
	}

	fmt.Printf("Multi-server aggregation complete: %d total filtered files\n", len(aggregatedFilteredFiles))

	// Get current working directory to ensure we create files in the right location
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Printf("Error getting current directory: %v\n", err)
		h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to get current directory", err)
		return
	}

	// Create file with absolute path
	filePath := fmt.Sprintf("%s/%s/%s", currentDir, constants.PCAPDownloaderDir, constants.AggregatedLogFile)
	file, err := os.Create(filePath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		h.sendErrorResponse(w, http.StatusInternalServerError, constants.ErrorCreateFile, err)
		return
	}
	defer file.Close()

	for _, line := range aggregatedFilteredFiles {
		_, err := file.WriteString(line + "\n")
		if err != nil {
			fmt.Printf("Error writing to file: %v\n", err)
			h.sendErrorResponse(w, http.StatusInternalServerError, "Failed to write to output file", err)
			return
		}
	}
	// run ./PCAPDownloader/download_pcaps.sh asynchronously
	var environment string
	if len(servers) > 0 {
		serverInfo := h.serverRegistry.GetAllServers()[servers[0]]
		environment = serverInfo.Environment
	}
	h.runPCAPDownloadScript(environment, fileName)

	fmt.Println("Aggregated logs written to PCAPDownloader/aggregated_logs.txt")
	h.sendSuccessResponse(w, aggregatedResponse)

}

func (h *LogHandler) getFileService(serverKey string) (*service.FileService, error) {

	fileService, exists := h.fileServices[serverKey]
	if !exists {
		return nil, fmt.Errorf("server '%s' is not configured or available", serverKey)
	}
	return fileService, nil
}

func (h *LogHandler) HandleServerList(w http.ResponseWriter, r *http.Request) {
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeApplicationJSON)
	w.WriteHeader(http.StatusOK)

	serverList := make(map[string]interface{})
	serverList["available_servers"] = h.serverRegistry.GetServerNames()
	serverList["servers"] = h.serverRegistry.GetAllServers()

	if err := json.NewEncoder(w).Encode(serverList); err != nil {
		http.Error(w, constants.InternalServerError, http.StatusInternalServerError)
		return
	}
}

func (h *LogHandler) sendErrorResponse(w http.ResponseWriter, statusCode int, message string, err error) {
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeApplicationJSON)
	w.WriteHeader(statusCode)

	errorResponse := map[string]string{
		"error":   message,
		"details": err.Error(),
	}

	json.NewEncoder(w).Encode(errorResponse)
}

func (h *LogHandler) sendSuccessResponse(w http.ResponseWriter, response *models.LogResponse) {
	w.Header().Set(constants.HeaderContentType, constants.ContentTypeApplicationJSON)
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		fmt.Printf("Error encoding response: %v\n", err)
		http.Error(w, constants.InternalServerError, http.StatusInternalServerError)
		return
	}
}

// runPCAPDownloadScript runs the PCAP download script asynchronously
func (h *LogHandler) runPCAPDownloadScript(environment, fileName string) {
	go func() {
		fmt.Println("Starting PCAP download script...")

		// Get current working directory
		originalDir, err := os.Getwd()
		if err != nil {
			fmt.Printf("Error getting current directory: %v\n", err)
			return
		}

		// Change to PCAPDownloader directory
		pcapDir := fmt.Sprintf("%s/PCAPDownloader", originalDir)
		err = os.Chdir(pcapDir)
		if err != nil {
			fmt.Printf("Error changing directory to %s: %v\n", pcapDir, err)
			return
		}

		// Ensure we restore the original directory when done
		defer func() {
			err := os.Chdir(originalDir)
			if err != nil {
				fmt.Printf("Error restoring directory to %s: %v\n", originalDir, err)
			}
		}()

		var cmd *exec.Cmd
		if fileName != "" {
			if environment != "" {
				// Multi-server mode: ./download_pcaps.sh <env> <fileName>
				cmd = exec.Command("./download_pcaps.sh", environment, fileName)
			} else {
				// Single server mode: ./download_pcaps.sh <fileName>
				cmd = exec.Command("./download_pcaps.sh", fileName)
			}
		} else {
			// No fileName provided, use default based on current timestamp
			defaultFileName := fmt.Sprintf("issue-%d", time.Now().Unix())
			if environment != "" {
				cmd = exec.Command("./download_pcaps.sh", environment, defaultFileName)
			} else {
				cmd = exec.Command("./download_pcaps.sh", defaultFileName)
			}
		}

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		if err != nil {
			fmt.Printf("Error running download script: %v\n", err)
			return
		}

		// run find proxy* -type f -name "*.pcap*" ! -name "*.gz" -print0 | xargs -0 mergecap -w cookHoldMerge.pcap
		err = executeShellCommand("find proxy* -type f -name \"*.pcap*\" ! -name \"*.gz\" -print0 | xargs -0 mergecap -w cookHoldMerge.pcap")
		if err != nil {
			fmt.Printf("Error merging PCAP files: %v\n", err)
			return
		}
		fmt.Println("PCAP download script completed.")
	}()
} // executeShellCommand executes a shell command and returns any error
func executeShellCommand(command string) error {
	cmd := exec.Command("bash", "-c", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("Command execution failed: %s\nOutput: %s\n", err.Error(), string(output))
		return err
	}
	fmt.Printf("Command executed successfully. Output: %s\n", string(output))
	return nil
}
