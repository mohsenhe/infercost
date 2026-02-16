// Package config provides configuration loading for the kubecostai agent.
// All values are sourced from environment variables with sensible defaults.
package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// AgentConfig holds all runtime configuration for the agent.
type AgentConfig struct {
	ClusterID          string        // KUBECOSTAI_CLUSTER_ID
	APIKey             string        // KUBECOSTAI_API_KEY
	ServerAddr         string        // KUBECOSTAI_SERVER_ADDR
	DCGMEndpoint       string        // KUBECOSTAI_DCGM_ENDPOINT
	CollectInterval    time.Duration // KUBECOSTAI_COLLECT_INTERVAL
	BatchSize          int           // KUBECOSTAI_BATCH_SIZE
	BatchFlushInterval time.Duration // KUBECOSTAI_BATCH_FLUSH_INTERVAL
	UseMockCollector   bool          // KUBECOSTAI_MOCK_COLLECTOR
	MockGPUCount       int           // KUBECOSTAI_MOCK_GPU_COUNT
}

// Load reads environment variables and returns a fully populated AgentConfig.
// Missing variables fall back to sensible defaults.
func Load() AgentConfig {
	return AgentConfig{
		ClusterID:          getEnv("KUBECOSTAI_CLUSTER_ID", "default-cluster"),
		APIKey:             getEnv("KUBECOSTAI_API_KEY", ""),
		ServerAddr:         getEnv("KUBECOSTAI_SERVER_ADDR", "localhost:50051"),
		DCGMEndpoint:       getEnv("KUBECOSTAI_DCGM_ENDPOINT", "http://localhost:9400"),
		CollectInterval:    getDurationEnv("KUBECOSTAI_COLLECT_INTERVAL", 30*time.Second),
		BatchSize:          getIntEnv("KUBECOSTAI_BATCH_SIZE", 100),
		BatchFlushInterval: getDurationEnv("KUBECOSTAI_BATCH_FLUSH_INTERVAL", 10*time.Second),
		UseMockCollector:   getBoolEnv("KUBECOSTAI_MOCK_COLLECTOR", false),
		MockGPUCount:       getIntEnv("KUBECOSTAI_MOCK_GPU_COUNT", 4),
	}
}

// getEnv returns the value of the environment variable named by key,
// or fallback if the variable is not set or empty.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getIntEnv returns the integer value of the environment variable named by key,
// or fallback if the variable is not set, empty, or not a valid integer.
func getIntEnv(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		log.Printf("config: invalid int for %s=%q, using default %d", key, v, fallback)
		return fallback
	}
	return n
}

// getBoolEnv returns the boolean value of the environment variable named by key,
// or fallback if the variable is not set, empty, or not a valid boolean.
// Accepted truthy values: "true", "1", "yes" (case-insensitive via strconv).
func getBoolEnv(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		log.Printf("config: invalid bool for %s=%q, using default %v", key, v, fallback)
		return fallback
	}
	return b
}

// getDurationEnv returns the duration value of the environment variable named
// by key, or fallback if the variable is not set, empty, or not a valid
// duration string (e.g. "30s", "5m", "100ms").
func getDurationEnv(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Printf("config: invalid duration for %s=%q, using default %s", key, v, fallback)
		return fallback
	}
	return d
}
