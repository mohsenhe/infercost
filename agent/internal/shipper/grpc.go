package shipper

import (
	"context"
	"fmt"
	"time"

	"github.com/kubecostai/agent/internal/collector"
	"github.com/kubecostai/agent/internal/watcher"
	pb "github.com/kubecostai/agent/pkg/telemetrypb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// GRPCShipper sends telemetry batches to the backend via gRPC.
type GRPCShipper struct {
	conn      *grpc.ClientConn
	client    pb.TelemetryServiceClient
	clusterID string
	apiKey    string
}

// NewGRPCShipper creates a new GRPCShipper that connects to the given
// server address using insecure credentials.
func NewGRPCShipper(serverAddr, clusterID, apiKey string) (*GRPCShipper, error) {
	conn, err := grpc.NewClient(serverAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("grpc dial: %w", err)
	}
	return &GRPCShipper{
		conn:      conn,
		client:    pb.NewTelemetryServiceClient(conn),
		clusterID: clusterID,
		apiKey:    apiKey,
	}, nil
}

// SendGPUMetrics converts internal GPU metrics to protobuf and sends them
// as a batch to the backend.
func (s *GRPCShipper) SendGPUMetrics(metrics []collector.GPUMetric) error {
	pbMetrics := make([]*pb.GPUMetric, len(metrics))
	for i, m := range metrics {
		pbMetrics[i] = &pb.GPUMetric{
			ClusterId:          s.clusterID,
			GpuIndex:           int32(m.GPUIndex),
			GpuUuid:            m.GPUUUID,
			UtilizationPercent: m.Utilization,
			MemoryUsedBytes:    m.MemoryUsedBytes,
			MemoryTotalBytes:   m.MemoryTotalBytes,
			PowerDrawWatts:     m.PowerDrawWatts,
			TemperatureCelsius: m.TemperatureCelsius,
			Timestamp:          timestamppb.New(m.Timestamp),
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.client.SendGPUMetrics(ctx, &pb.GPUMetricsBatch{
		ClusterId: s.clusterID,
		ApiKey:    s.apiKey,
		Metrics:   pbMetrics,
	})
	return err
}

// SendResourceSnapshots converts internal pod snapshots to protobuf and sends
// them as a batch to the backend.
func (s *GRPCShipper) SendResourceSnapshots(snapshots []watcher.PodSnapshot) error {
	pbSnapshots := make([]*pb.ResourceSnapshot, len(snapshots))
	for i, snap := range snapshots {
		pbSnapshots[i] = &pb.ResourceSnapshot{
			ClusterId:          s.clusterID,
			PodName:            snap.PodName,
			Namespace:          snap.Namespace,
			NodeName:           snap.NodeName,
			CpuRequestMilli:    snap.CPURequestMilli,
			CpuLimitMilli:      snap.CPULimitMilli,
			MemoryRequestBytes: snap.MemoryRequestBytes,
			MemoryLimitBytes:   snap.MemoryLimitBytes,
			GpuRequest:         snap.GPURequest,
			GpuLimit:           snap.GPULimit,
			Labels:             snap.Labels,
			Annotations:        snap.Annotations,
			PodPhase:           snap.PodPhase,
			StartTime:          timestamppb.New(snap.StartTime),
			Timestamp:          timestamppb.New(snap.Timestamp),
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := s.client.SendResourceSnapshots(ctx, &pb.ResourceSnapshotBatch{
		ClusterId: s.clusterID,
		ApiKey:    s.apiKey,
		Snapshots: pbSnapshots,
	})
	return err
}

// Close closes the underlying gRPC connection.
func (s *GRPCShipper) Close() error {
	return s.conn.Close()
}
