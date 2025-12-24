package service

import (
	"fmt"
	"strings"
	"time"

	"github.com/ashwinm/go-http-server/internal/models"
)

type FileService struct {
	sshClient SSHService
	logsPath  string
}

func NewFileService(sshClient SSHService, logsPath string) *FileService {
	return &FileService{
		sshClient: sshClient,
		logsPath:  logsPath,
	}
}

func (f *FileService) GetPCAPFiles(startTime, endTime string) (*models.LogResponse, error) {

	client, err := f.sshClient.Connect()
	if err != nil {
		return nil, fmt.Errorf("failed to connect via SSH: %w", err)
	}
	defer func() {
		client.Close()
	}()

	command := fmt.Sprintf("ls %s | grep .gz", f.logsPath)
	output, err := f.sshClient.ExecuteCommand(client, command)
	if err != nil {
		return nil, fmt.Errorf("failed to execute command: %w", err)
	}

	allFiles := strings.Split(string(output), "\n")

	filteredFiles, err := f.filterFilesByDateRange(allFiles, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to filter files: %w", err)
	}

	return &models.LogResponse{
		Files:         removeEmptyStrings(allFiles),
		FilteredFiles: filteredFiles,
		Message:       "Successfully retrieved and filtered PCAP files",
	}, nil
}

func (f *FileService) filterFilesByDateRange(files []string, startTime, endTime string) ([]string, error) {
	startTimeInDateTimeFormat, err := time.Parse("20060102_150405", startTime)
	if err != nil {
		return nil, fmt.Errorf("error parsing start date: %w", err)
	}

	endTimeInDateTimeFormat, err := time.Parse("20060102_150405", endTime)
	if err != nil {
		return nil, fmt.Errorf("error parsing end date: %w", err)
	}

	var filteredFiles []string
	for _, line := range files {
		if strings.TrimSpace(line) == "" {
			continue
		}

		fileDateTime, err := f.extractDateTimeFromFilename(line)
		if err != nil {
			fmt.Printf("Error parsing date from filename %s: %v\n", line, err)
			continue
		}

		if fileDateTime.After(startTimeInDateTimeFormat) && fileDateTime.Before(endTimeInDateTimeFormat) {
			filteredFiles = append(filteredFiles, line)
		}
	}

	return filteredFiles, nil
}

func (f *FileService) extractDateTimeFromFilename(filename string) (time.Time, error) {
	parts := strings.Split(filename, "_")
	if len(parts) < 3 {
		return time.Time{}, fmt.Errorf("invalid filename format: %s", filename)
	}

	dateTimeStr := parts[2] + "_" + parts[3]
	dateTimeStr = strings.TrimSuffix(dateTimeStr, ".gz")

	return time.Parse("20060102_150405", dateTimeStr)
}

func removeEmptyStrings(slice []string) []string {
	var result []string
	for _, s := range slice {
		if strings.TrimSpace(s) != "" {
			result = append(result, s)
		}
	}
	return result
}
