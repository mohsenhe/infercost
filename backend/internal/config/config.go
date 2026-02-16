package config

import "os"

// ServerConfig holds all configuration for the backend server.
type ServerConfig struct {
	GRPCAddr      string // Address for gRPC server
	HTTPAddr      string // Address for HTTP server
	APIKey        string // API key for authenticating telemetry clients
	ClickHouseDSN string // ClickHouse connection string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() ServerConfig {
	return ServerConfig{
		GRPCAddr:      envOrDefault("KUBECOSTAI_GRPC_ADDR", ":50051"),
		HTTPAddr:      envOrDefault("KUBECOSTAI_HTTP_ADDR", ":8080"),
		APIKey:        envOrDefault("KUBECOSTAI_API_KEY", "dev-key"),
		ClickHouseDSN: envOrDefault("KUBECOSTAI_CLICKHOUSE_DSN", "clickhouse://localhost:9000/kubecostai"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
