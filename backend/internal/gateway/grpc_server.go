package gateway

import (
	"context"
	"fmt"
	"log"
	"sync"

	pb "github.com/kubecostai/backend/pkg/telemetrypb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MetricsStore defines the interface for persisting telemetry data.
type MetricsStore interface {
	InsertGPUMetrics(ctx context.Context, batch *pb.GPUMetricsBatch) (int, error)
	InsertResourceSnapshots(ctx context.Context, batch *pb.ResourceSnapshotBatch) (int, error)
}

// MockStore implements MetricsStore by counting inserted items without
// persisting them. Useful for testing and as a fallback before ClickHouse
// is wired in.
type MockStore struct {
	mu               sync.Mutex
	GPUMetricsCount  int
	SnapshotsCount   int
}

// InsertGPUMetrics counts the metrics in the batch and returns the count.
func (m *MockStore) InsertGPUMetrics(_ context.Context, batch *pb.GPUMetricsBatch) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := len(batch.GetMetrics())
	m.GPUMetricsCount += count
	return count, nil
}

// InsertResourceSnapshots counts the snapshots in the batch and returns the count.
func (m *MockStore) InsertResourceSnapshots(_ context.Context, batch *pb.ResourceSnapshotBatch) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := len(batch.GetSnapshots())
	m.SnapshotsCount += count
	return count, nil
}

// TelemetryServer implements the gRPC TelemetryServiceServer interface.
type TelemetryServer struct {
	pb.UnimplementedTelemetryServiceServer
	store  MetricsStore
	apiKey string
}

// NewTelemetryServer creates a TelemetryServer with the given store and API key.
func NewTelemetryServer(store MetricsStore, apiKey string) *TelemetryServer {
	return &TelemetryServer{
		store:  store,
		apiKey: apiKey,
	}
}

// SendGPUMetrics validates the API key and inserts GPU metrics into the store.
func (s *TelemetryServer) SendGPUMetrics(ctx context.Context, batch *pb.GPUMetricsBatch) (*pb.SendResponse, error) {
	if err := s.validateAPIKey(batch.GetApiKey()); err != nil {
		return nil, err
	}

	count, err := s.store.InsertGPUMetrics(ctx, batch)
	if err != nil {
		log.Printf("ERROR inserting GPU metrics: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to insert GPU metrics: %v", err)
	}

	return &pb.SendResponse{
		Success:       true,
		Message:       fmt.Sprintf("accepted %d GPU metrics", count),
		AcceptedCount: int32(count),
	}, nil
}

// SendResourceSnapshots validates the API key and inserts resource snapshots into the store.
func (s *TelemetryServer) SendResourceSnapshots(ctx context.Context, batch *pb.ResourceSnapshotBatch) (*pb.SendResponse, error) {
	if err := s.validateAPIKey(batch.GetApiKey()); err != nil {
		return nil, err
	}

	count, err := s.store.InsertResourceSnapshots(ctx, batch)
	if err != nil {
		log.Printf("ERROR inserting resource snapshots: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to insert resource snapshots: %v", err)
	}

	return &pb.SendResponse{
		Success:       true,
		Message:       fmt.Sprintf("accepted %d resource snapshots", count),
		AcceptedCount: int32(count),
	}, nil
}

// validateAPIKey checks that the provided key matches the server's configured API key.
func (s *TelemetryServer) validateAPIKey(key string) error {
	if key != s.apiKey {
		return status.Errorf(codes.Unauthenticated, "invalid API key")
	}
	return nil
}
