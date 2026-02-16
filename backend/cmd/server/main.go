package main

import (
	"log"
	"net"

	"github.com/kubecostai/backend/internal/config"
	"github.com/kubecostai/backend/internal/gateway"
	pb "github.com/kubecostai/backend/pkg/telemetrypb"
	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	log.Printf("kubecostai-server starting (gRPC=%s, HTTP=%s)", cfg.GRPCAddr, cfg.HTTPAddr)

	// Use MockStore until ClickHouse is wired in (Task 9).
	store := &gateway.MockStore{}

	// --- gRPC server ---
	grpcServer := grpc.NewServer()
	telemetrySrv := gateway.NewTelemetryServer(store, cfg.APIKey)
	pb.RegisterTelemetryServiceServer(grpcServer, telemetrySrv)

	go func() {
		lis, err := net.Listen("tcp", cfg.GRPCAddr)
		if err != nil {
			log.Fatalf("failed to listen on %s: %v", cfg.GRPCAddr, err)
		}
		log.Printf("gRPC server listening on %s", cfg.GRPCAddr)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	// --- HTTP server ---
	// queryStore is nil for now; data endpoints will return 503.
	// It will be replaced with a real ClickHouse-backed store in Task 9.
	httpServer := gateway.NewHTTPServer(nil)
	log.Printf("HTTP server listening on %s", cfg.HTTPAddr)
	if err := httpServer.Run(cfg.HTTPAddr); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
