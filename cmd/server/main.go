package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/ashwinm/go-http-server/internal/config"
	"github.com/ashwinm/go-http-server/internal/constants"
	"github.com/ashwinm/go-http-server/internal/handler"
	"github.com/ashwinm/go-http-server/internal/service"
)

func main() {
	fmt.Println("🚀 Starting Go HTTP Server...")

	// Initialize server registry
	serverRegistry := config.NewServerRegistry()

	// Check if we have any servers configured
	servers := serverRegistry.GetAllServers()
	if len(servers) == 0 {
		log.Fatal("❌ No servers configured. Please check your environment variables.")
	}

	fmt.Printf("📊 Configured servers: %d\n", len(servers))
	for key, server := range servers {
		fmt.Printf("  - %s: %s@%s:%s (%s/%s)\n", key, server.User, server.Host, server.Port, server.Environment, server.ProxyName)
	}

	// Initialize file services for each server
	fileServices := make(map[string]*service.FileService)
	for serverKey, serverInfo := range servers {
		// Create SSH client for this server
		sshClient, err := service.NewSSHClient(serverInfo.KeyPath, serverInfo.User, serverInfo.Host, serverInfo.Port)
		if err != nil {
			log.Printf("❌ Failed to create SSH client for %s: %v", serverKey, err)
			continue
		}

		// Create file service with the SSH client
		fileService := service.NewFileService(sshClient, serverInfo.LogsPath)
		fileServices[serverKey] = fileService
		fmt.Printf("✅ Initialized file service for %s\n", serverKey)
	}

	// Check if we have any working file services
	if len(fileServices) == 0 {
		log.Fatal("❌ No working file services could be initialized. Please check your server configurations.")
	}

	// Initialize handlers
	logHandler := handler.NewLogHandler(fileServices, serverRegistry)

	// Setup routes
	http.HandleFunc("/api/logs", logHandler.HandleLogs)
	http.HandleFunc("/api/servers", logHandler.HandleServerList)

	// Health check endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(constants.HeaderContentType, constants.ContentTypeApplicationJSON)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"` + constants.StatusHealthy + `","servers":` + fmt.Sprintf("%d", len(servers)) + `}`))
	})

	// Root endpoint with API documentation
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		response := `{
			"service": "Go HTTP Server",
			"version": "1.0.0",
			"endpoints": {
				"GET /health": "Health check",
				"GET /api/servers": "List available servers",
				"GET /api/logs": "Fetch PCAP logs",
				"GET /api/logs?startTime=YYYY-MM-DDTHH:MM:SS&endTime=YYYY-MM-DDTHH:MM:SS&server=<server>&fileName=<issue-name>": "Fetch and download PCAP logs"
			},
			"servers_configured": ` + fmt.Sprintf("%d", len(servers)) + `
		}`
		w.Write([]byte(response))
	})

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	fmt.Printf("🌐 Server starting on port %s\n", port)
	fmt.Printf("📡 API endpoints:\n")
	fmt.Printf("   GET  /health                    - Health check\n")
	fmt.Printf("   GET  /api/servers               - List servers\n")
	fmt.Printf("   GET  /api/logs                  - Fetch PCAP logs\n")
	fmt.Printf("   GET  /                          - API documentation\n")
	fmt.Printf("\n🔗 Example requests:\n")
	fmt.Printf("   curl http://localhost:%s/health\n", port)
	fmt.Printf("   curl http://localhost:%s/api/servers\n", port)
	fmt.Printf("   curl \"http://localhost:%s/api/logs?startTime=2025-12-01T00:00:00&endTime=2025-12-02T00:00:00&server=uat&fileName=issue-123\"\n", port)

	fmt.Println("\n✨ Server is ready to handle requests!")

	// Start the server
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("❌ Failed to start server:", err)
	}
}
