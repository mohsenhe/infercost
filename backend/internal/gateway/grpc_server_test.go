package gateway

import (
	"context"
	"testing"

	pb "github.com/kubecostai/backend/pkg/telemetrypb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSendGPUMetricsValidatesAPIKey(t *testing.T) {
	store := &MockStore{}
	server := NewTelemetryServer(store, "test-key")
	ctx := context.Background()

	t.Run("valid API key", func(t *testing.T) {
		batch := &pb.GPUMetricsBatch{
			ClusterId: "cluster-1",
			ApiKey:    "test-key",
			Metrics: []*pb.GPUMetric{
				{
					ClusterId:          "cluster-1",
					NodeName:           "node-1",
					GpuIndex:           0,
					UtilizationPercent: 75.5,
				},
				{
					ClusterId:          "cluster-1",
					NodeName:           "node-1",
					GpuIndex:           1,
					UtilizationPercent: 80.0,
				},
			},
		}

		resp, err := server.SendGPUMetrics(ctx, batch)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if !resp.Success {
			t.Fatalf("expected success=true, got false")
		}
		if resp.AcceptedCount != 2 {
			t.Fatalf("expected accepted_count=2, got %d", resp.AcceptedCount)
		}
		if store.GPUMetricsCount != 2 {
			t.Fatalf("expected store GPUMetricsCount=2, got %d", store.GPUMetricsCount)
		}
	})

	t.Run("invalid API key", func(t *testing.T) {
		batch := &pb.GPUMetricsBatch{
			ClusterId: "cluster-1",
			ApiKey:    "wrong-key",
			Metrics: []*pb.GPUMetric{
				{ClusterId: "cluster-1"},
			},
		}

		_, err := server.SendGPUMetrics(ctx, batch)
		if err == nil {
			t.Fatal("expected error for invalid API key, got nil")
		}

		st, ok := status.FromError(err)
		if !ok {
			t.Fatalf("expected gRPC status error, got: %v", err)
		}
		if st.Code() != codes.Unauthenticated {
			t.Fatalf("expected code Unauthenticated, got %v", st.Code())
		}
	})
}

func TestSendResourceSnapshotsValidatesAPIKey(t *testing.T) {
	store := &MockStore{}
	server := NewTelemetryServer(store, "test-key")
	ctx := context.Background()

	t.Run("valid API key", func(t *testing.T) {
		batch := &pb.ResourceSnapshotBatch{
			ClusterId: "cluster-1",
			ApiKey:    "test-key",
			Snapshots: []*pb.ResourceSnapshot{
				{
					ClusterId: "cluster-1",
					PodName:   "pod-1",
					Namespace: "default",
				},
			},
		}

		resp, err := server.SendResourceSnapshots(ctx, batch)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if !resp.Success {
			t.Fatalf("expected success=true, got false")
		}
		if resp.AcceptedCount != 1 {
			t.Fatalf("expected accepted_count=1, got %d", resp.AcceptedCount)
		}
	})

	t.Run("invalid API key", func(t *testing.T) {
		batch := &pb.ResourceSnapshotBatch{
			ClusterId: "cluster-1",
			ApiKey:    "bad-key",
			Snapshots: []*pb.ResourceSnapshot{
				{ClusterId: "cluster-1"},
			},
		}

		_, err := server.SendResourceSnapshots(ctx, batch)
		if err == nil {
			t.Fatal("expected error for invalid API key, got nil")
		}

		st, ok := status.FromError(err)
		if !ok {
			t.Fatalf("expected gRPC status error, got: %v", err)
		}
		if st.Code() != codes.Unauthenticated {
			t.Fatalf("expected code Unauthenticated, got %v", st.Code())
		}
	})
}

func TestMockStoreCountsItems(t *testing.T) {
	store := &MockStore{}
	ctx := context.Background()

	// Insert GPU metrics
	gpuBatch := &pb.GPUMetricsBatch{
		Metrics: []*pb.GPUMetric{{}, {}, {}},
	}
	count, err := store.InsertGPUMetrics(ctx, gpuBatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected count=3, got %d", count)
	}

	// Insert resource snapshots
	snapBatch := &pb.ResourceSnapshotBatch{
		Snapshots: []*pb.ResourceSnapshot{{}, {}},
	}
	count, err = store.InsertResourceSnapshots(ctx, snapBatch)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected count=2, got %d", count)
	}

	// Verify cumulative counts
	if store.GPUMetricsCount != 3 {
		t.Fatalf("expected GPUMetricsCount=3, got %d", store.GPUMetricsCount)
	}
	if store.SnapshotsCount != 2 {
		t.Fatalf("expected SnapshotsCount=2, got %d", store.SnapshotsCount)
	}
}
