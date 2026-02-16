package main

import (
	"log"
	"net"

	"github.com/kubecostai/backend/internal/config"
	"github.com/kubecostai/backend/internal/gateway"
	"github.com/kubecostai/backend/internal/store"
	pb "github.com/kubecostai/backend/pkg/telemetrypb"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	log.Printf("kubecostai-server starting (gRPC=%s, HTTP=%s)", cfg.GRPCAddr, cfg.HTTPAddr)

	// Try to connect to ClickHouse.
	chStore, err := store.NewClickHouseStore(cfg.ClickHouseDSN)
	var metricsStore gateway.MetricsStore
	var queryStore gateway.QueryStore

	if err != nil {
		log.Printf("WARNING: ClickHouse unavailable (%v), using mock store for gRPC", err)
		metricsStore = &gateway.MockStore{}
		queryStore = nil // HTTP data endpoints will return 503
	} else {
		log.Printf("ClickHouse connected successfully")
		// Use the same ClickHouseStore for both interfaces
		metricsStore = chStore
		queryStore = chStore
	}

	// Start gRPC server in a goroutine
	go startGRPC(cfg.GRPCAddr, metricsStore, cfg.APIKey)

	// Start HTTP server (blocking)
	startHTTP(cfg.HTTPAddr, queryStore)
}

// startGRPC initializes and runs the gRPC telemetry server.
func startGRPC(addr string, store gateway.MetricsStore, apiKey string) {
	grpcServer := grpc.NewServer()
	telemetrySrv := gateway.NewTelemetryServer(store, apiKey)
	pb.RegisterTelemetryServiceServer(grpcServer, telemetrySrv)

	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", addr, err)
	}

	log.Printf("gRPC server listening on %s", addr)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC server error: %v", err)
	}
}

// startHTTP initializes and runs the HTTP REST API server.
func startHTTP(addr string, store gateway.QueryStore) {
	httpServer := gateway.NewHTTPServer(store)
	log.Printf("HTTP server listening on %s", addr)
	if err := httpServer.Run(addr); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
