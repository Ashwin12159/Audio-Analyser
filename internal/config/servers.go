package config

import (
	"fmt"
)

type ServerInfo struct {
	Name        string
	Host        string
	Port        string
	User        string
	LogsPath    string
	KeyPath     string
	Environment string // New: uat, dev, prod
	ProxyName   string // New: proxy1, proxy2, etc.
}

type ServerRegistry struct {
	servers map[string]*ServerInfo
}

func NewServerRegistry() *ServerRegistry {
	registry := &ServerRegistry{
		servers: make(map[string]*ServerInfo),
	}

	// Register servers from environment variables or defaults
	registry.registerServersFromEnv()

	return registry
}

func (r *ServerRegistry) registerServersFromEnv() {
	// Register UAT servers
	r.RegisterServer("uat-proxy1", &ServerInfo{
		Name:        "UAT Proxy 1",
		Host:        getEnv("UAT_HOST", "54.159.106.24"),
		Port:        getEnv("UAT_PORT", "2224"),
		User:        getEnv("UAT_USER", "admin"),
		LogsPath:    getEnv("UAT_LOGS_PATH", "/tcpdump/rotate/proxy1/"),
		KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
		Environment: "uat",
		ProxyName:   "proxy1",
	})

	r.RegisterServer("uat-proxy2", &ServerInfo{
		Name:        "UAT Proxy 2",
		Host:        getEnv("UAT_HOST", "54.159.106.24"),
		Port:        getEnv("UAT_PROXY2_PORT", "2227"),
		User:        getEnv("UAT_USER", "admin"),
		LogsPath:    getEnv("UAT_PROXY2_LOGS_PATH", "/tcpdump/rotate/proxy2/"),
		KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
		Environment: "uat",
		ProxyName:   "proxy2",
	})

	// Register UK-CSP servers
	if ukCspHost := getEnv("UK_CSP_HOST", ""); ukCspHost != "" {
		r.RegisterServer("uk-csp-proxy1", &ServerInfo{
			Name:        "UK-CSP Proxy 1",
			Host:        ukCspHost,
			Port:        getEnv("UK_CSP_PORT_PROXY1", "2224"),
			User:        getEnv("UK_CSP_USER", "admin"),
			LogsPath:    getEnv("UK_CSP_LOGS_PATH", "/tcpdump/rotate/proxy1/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-csp",
			ProxyName:   "proxy1",
		})

		r.RegisterServer("uk-csp-proxy2", &ServerInfo{
			Name:        "UK-CSP Proxy 2",
			Host:        ukCspHost,
			Port:        getEnv("UK_CSP_PORT_PROXY2", "2225"),
			User:        getEnv("UK_CSP_USER", "admin"),
			LogsPath:    getEnv("UK_CSP_LOGS_PATH_PROXY2", "/tcpdump/rotate/proxy2/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-csp",
			ProxyName:   "proxy2",
		})
	}

	// Register UK-CS-VS servers
	if ukCsVsHost := getEnv("UK_CS_VS_HOST", ""); ukCsVsHost != "" {
		r.RegisterServer("uk-cs-vs-proxy1", &ServerInfo{
			Name:        "UK-CS-VS Proxy 1",
			Host:        ukCsVsHost,
			Port:        getEnv("UK_CS_VS_PORT_PROXY1", "2244"),
			User:        getEnv("UK_CS_VS_USER", "admin"),
			LogsPath:    getEnv("UK_CS_VS_LOGS_PATH", "/tcpdump/rotate/proxy1/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-cs-vs",
			ProxyName:   "proxy1",
		})

		r.RegisterServer("uk-cs-vs-proxy2", &ServerInfo{
			Name:        "UK-CS-VS Proxy 2",
			Host:        ukCsVsHost,
			Port:        getEnv("UK_CS_VS_PORT_PROXY2", "2247"),
			User:        getEnv("UK_CS_VS_USER", "admin"),
			LogsPath:    getEnv("UK_CS_VS_LOGS_PATH_PROXY2", "/tcpdump/rotate/proxy2/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-cs-vs",
			ProxyName:   "proxy2",
		})
	}
	// UK-CSIQ Environment Configuration
	if ukCsiqHost := getEnv("UK_CSIQ_HOST", ""); ukCsiqHost != "" {
		r.RegisterServer("uk-csiq-proxy1", &ServerInfo{
			Name:        "UK-CSIQ Proxy 1",
			Host:        ukCsiqHost,
			Port:        getEnv("UK_CSIQ_PORT_PROXY1", "2264"),
			User:        getEnv("UK_CSIQ_USER", "admin"),
			LogsPath:    getEnv("UK_CSIQ_LOGS_PATH", "/tcpdump/rotate/proxy1/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-csiq",
			ProxyName:   "proxy1",
		})

		r.RegisterServer("uk-csiq-proxy2", &ServerInfo{
			Name:        "UK-CSIQ Proxy 2",
			Host:        ukCsiqHost,
			Port:        getEnv("UK_CSIQ_PORT_PROXY2", "2267"),
			User:        getEnv("UK_CSIQ_USER", "admin"),
			LogsPath:    getEnv("UK_CSIQ_LOGS_PATH_PROXY2", "/tcpdump/rotate/proxy2/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "uk-csiq",
			ProxyName:   "proxy2",
		})
	}

	// AU-CSP Environment Configuration
	if auCspHost := getEnv("AU_CSP_HOST", ""); auCspHost != "" {
		r.RegisterServer("au-csp-proxy1", &ServerInfo{
			Name:        "AU-CSP Proxy 1",
			Host:        auCspHost,
			Port:        getEnv("AU_CSP_PORT_PROXY1", "2284"),
			User:        getEnv("AU_CSP_USER", "admin"),
			LogsPath:    getEnv("AU_CSP_LOGS_PATH", "/tcpdump/rotate/proxy1/"),
			KeyPath:     getEnv("SSH_KEY_PATH", "/home/ashwinm/.ssh/id_ecdsa"),
			Environment: "au-csp",
			ProxyName:   "proxy1",
		})
	}

}

func (r *ServerRegistry) RegisterServer(key string, server *ServerInfo) {
	r.servers[key] = server
}

func (r *ServerRegistry) GetServer(key string) (*ServerInfo, error) {
	server, exists := r.servers[key]
	if !exists {
		return nil, fmt.Errorf("server '%s' not found", key)
	}
	return server, nil
}

func (r *ServerRegistry) GetAllServers() map[string]*ServerInfo {
	return r.servers
}

func (r *ServerRegistry) GetServerNames() []string {
	environments := make(map[string]bool)
	for _, server := range r.servers {
		environments[server.Environment] = true
	}

	var names []string
	for env := range environments {
		names = append(names, env)
	}
	return names
}

func (r *ServerRegistry) GetServerGroup(groupName string) []string {
	var servers []string

	// Find all servers for the given environment
	for serverKey, serverInfo := range r.servers {
		if serverInfo.Environment == groupName {
			servers = append(servers, serverKey)
		}
	}

	// If no servers found for environment, check if it's a specific server
	if len(servers) == 0 {
		if _, exists := r.servers[groupName]; exists {
			servers = append(servers, groupName)
		}
	}

	return servers
}
