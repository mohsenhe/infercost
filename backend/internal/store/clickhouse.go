// Package store provides ClickHouse-backed persistence for GPU metrics
// and resource snapshots, along with query methods for the REST API.
package store

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	"github.com/kubecostai/backend/internal/gateway"
	pb "github.com/kubecostai/backend/pkg/telemetrypb"
)

// Compile-time interface conformance checks.
var (
	_ gateway.MetricsStore = (*ClickHouseStore)(nil)
	_ gateway.QueryStore   = (*ClickHouseStore)(nil)
)

// ClickHouseStore implements both gateway.MetricsStore and gateway.QueryStore
// by writing to and reading from a ClickHouse instance.
type ClickHouseStore struct {
	conn driver.Conn
}

// NewClickHouseStore parses the given DSN, opens a connection to ClickHouse,
// and verifies connectivity with a ping. DSN format:
//
//	clickhouse://user:password@host:9000/kubecostai
func NewClickHouseStore(dsn string) (*ClickHouseStore, error) {
	opts, err := clickhouse.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse clickhouse DSN: %w", err)
	}

	conn, err := clickhouse.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("open clickhouse connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := conn.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping clickhouse: %w", err)
	}

	log.Printf("connected to ClickHouse at %v", opts.Addr)
	return &ClickHouseStore{conn: conn}, nil
}

// Close closes the underlying ClickHouse connection.
func (s *ClickHouseStore) Close() error {
	return s.conn.Close()
}

// ---------------------------------------------------------------------------
// MetricsStore interface (write path)
// ---------------------------------------------------------------------------

// InsertGPUMetrics batch-inserts GPU metrics from a protobuf batch into
// the kubecostai.gpu_metrics table. Returns the number of rows inserted.
func (s *ClickHouseStore) InsertGPUMetrics(ctx context.Context, batch *pb.GPUMetricsBatch) (int, error) {
	metrics := batch.GetMetrics()
	if len(metrics) == 0 {
		return 0, nil
	}

	b, err := s.conn.PrepareBatch(ctx, "INSERT INTO kubecostai.gpu_metrics")
	if err != nil {
		return 0, fmt.Errorf("prepare gpu_metrics batch: %w", err)
	}

	for _, m := range metrics {
		ts := time.Unix(m.GetTimestamp().GetSeconds(), int64(m.GetTimestamp().GetNanos()))
		if err := b.Append(
			m.GetClusterId(),
			m.GetNodeName(),
			m.GetPodName(),
			m.GetNamespace(),
			uint8(m.GetGpuIndex()),
			m.GetGpuUuid(),
			m.GetUtilizationPercent(),
			m.GetMemoryUsedBytes(),
			m.GetMemoryTotalBytes(),
			m.GetPowerDrawWatts(),
			m.GetTemperatureCelsius(),
			ts,
		); err != nil {
			_ = b.Abort()
			return 0, fmt.Errorf("append gpu_metrics row: %w", err)
		}
	}

	if err := b.Send(); err != nil {
		return 0, fmt.Errorf("send gpu_metrics batch: %w", err)
	}

	return len(metrics), nil
}

// InsertResourceSnapshots batch-inserts resource snapshots from a protobuf
// batch into the kubecostai.resource_snapshots table. Returns the number of
// rows inserted.
func (s *ClickHouseStore) InsertResourceSnapshots(ctx context.Context, batch *pb.ResourceSnapshotBatch) (int, error) {
	snapshots := batch.GetSnapshots()
	if len(snapshots) == 0 {
		return 0, nil
	}

	b, err := s.conn.PrepareBatch(ctx, "INSERT INTO kubecostai.resource_snapshots")
	if err != nil {
		return 0, fmt.Errorf("prepare resource_snapshots batch: %w", err)
	}

	for _, snap := range snapshots {
		ts := time.Unix(snap.GetTimestamp().GetSeconds(), int64(snap.GetTimestamp().GetNanos()))
		startTime := time.Unix(snap.GetStartTime().GetSeconds(), int64(snap.GetStartTime().GetNanos()))

		// end_time is Nullable in ClickHouse — pass nil if not set.
		var endTime *time.Time
		if snap.GetEndTime() != nil {
			t := time.Unix(snap.GetEndTime().GetSeconds(), int64(snap.GetEndTime().GetNanos()))
			endTime = &t
		}

		// Ensure maps are never nil (ClickHouse expects empty map, not nil).
		labels := snap.GetLabels()
		if labels == nil {
			labels = map[string]string{}
		}
		annotations := snap.GetAnnotations()
		if annotations == nil {
			annotations = map[string]string{}
		}

		if err := b.Append(
			snap.GetClusterId(),
			snap.GetPodName(),
			snap.GetNamespace(),
			snap.GetNodeName(),
			snap.GetNodeType(),
			snap.GetCpuRequestMilli(),
			snap.GetCpuLimitMilli(),
			snap.GetMemoryRequestBytes(),
			snap.GetMemoryLimitBytes(),
			snap.GetGpuRequest(),
			snap.GetGpuLimit(),
			labels,
			annotations,
			snap.GetPodPhase(),
			startTime,
			endTime,
			snap.GetIsSpot(),
			snap.GetOnDemandHourlyCost(),
			ts,
			// version column uses DEFAULT — omit it so ClickHouse auto-fills.
		); err != nil {
			_ = b.Abort()
			return 0, fmt.Errorf("append resource_snapshots row: %w", err)
		}
	}

	if err := b.Send(); err != nil {
		return 0, fmt.Errorf("send resource_snapshots batch: %w", err)
	}

	return len(snapshots), nil
}

// ---------------------------------------------------------------------------
// QueryStore interface (read path)
// ---------------------------------------------------------------------------

// GetClusterOverview returns an overview of GPU usage and estimated cost
// for a cluster over the given number of days.
func (s *ClickHouseStore) GetClusterOverview(clusterID string, days int) (map[string]interface{}, error) {
	ctx := context.Background()

	// Aggregate GPU hours and average utilization from cost_hourly.
	var gpuHours, avgUtil, avgMemUsed float64
	var sampleCount uint64

	row := s.conn.QueryRow(ctx, `
		SELECT
			coalesce(sum(gpu_seconds) / 3600, 0)   AS gpu_hours,
			coalesce(avg(avg_utilization), 0)       AS avg_utilization,
			coalesce(avg(avg_memory_used), 0)       AS avg_memory_used,
			coalesce(sum(sample_count), 0)          AS sample_count
		FROM kubecostai.cost_hourly
		WHERE cluster_id = @clusterID
		  AND hour >= now() - INTERVAL @days DAY
	`,
		clickhouse.Named("clusterID", clusterID),
		clickhouse.Named("days", days),
	)
	if err := row.Scan(&gpuHours, &avgUtil, &avgMemUsed, &sampleCount); err != nil {
		return nil, fmt.Errorf("query cluster overview (cost_hourly): %w", err)
	}

	// Estimate total cost from resource_snapshots.
	var estimatedCost float64
	row2 := s.conn.QueryRow(ctx, `
		SELECT coalesce(sum(hourly_cost), 0) AS estimated_cost
		FROM kubecostai.resource_snapshots
		WHERE cluster_id = @clusterID
		  AND timestamp >= now() - INTERVAL @days DAY
	`,
		clickhouse.Named("clusterID", clusterID),
		clickhouse.Named("days", days),
	)
	if err := row2.Scan(&estimatedCost); err != nil {
		return nil, fmt.Errorf("query cluster overview (resource_snapshots): %w", err)
	}

	return map[string]interface{}{
		"cluster_id":       clusterID,
		"days":             days,
		"gpu_hours":        gpuHours,
		"avg_utilization":  avgUtil,
		"avg_memory_used":  avgMemUsed,
		"sample_count":     sampleCount,
		"estimated_cost":   estimatedCost,
	}, nil
}

// GetNamespaceCosts returns per-namespace GPU cost breakdown for the given
// cluster over the specified number of days.
func (s *ClickHouseStore) GetNamespaceCosts(clusterID string, days int) ([]map[string]interface{}, error) {
	ctx := context.Background()

	rows, err := s.conn.Query(ctx, `
		SELECT
			namespace,
			sum(gpu_seconds) / 3600               AS gpu_hours,
			avg(avg_utilization)                   AS avg_utilization,
			count(DISTINCT pod_name)               AS pod_count
		FROM kubecostai.cost_hourly
		WHERE cluster_id = @clusterID
		  AND hour >= now() - INTERVAL @days DAY
		GROUP BY namespace
		ORDER BY gpu_hours DESC
	`,
		clickhouse.Named("clusterID", clusterID),
		clickhouse.Named("days", days),
	)
	if err != nil {
		return nil, fmt.Errorf("query namespace costs: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var namespace string
		var gpuHours, avgUtil float64
		var podCount uint64
		if err := rows.Scan(&namespace, &gpuHours, &avgUtil, &podCount); err != nil {
			return nil, fmt.Errorf("scan namespace costs row: %w", err)
		}
		results = append(results, map[string]interface{}{
			"namespace":       namespace,
			"gpu_hours":       gpuHours,
			"avg_utilization": avgUtil,
			"pod_count":       podCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate namespace costs: %w", err)
	}

	return results, nil
}

// GetWorkloadCosts returns per-pod GPU cost breakdown for a specific
// namespace in the given cluster over the specified number of days.
func (s *ClickHouseStore) GetWorkloadCosts(clusterID, namespace string, days int) ([]map[string]interface{}, error) {
	ctx := context.Background()

	rows, err := s.conn.Query(ctx, `
		SELECT
			pod_name,
			sum(gpu_seconds) / 3600               AS gpu_hours,
			avg(avg_utilization)                   AS avg_utilization,
			count(DISTINCT gpu_uuid)               AS gpu_count
		FROM kubecostai.cost_hourly
		WHERE cluster_id = @clusterID
		  AND namespace  = @namespace
		  AND hour >= now() - INTERVAL @days DAY
		GROUP BY pod_name
		ORDER BY gpu_hours DESC
	`,
		clickhouse.Named("clusterID", clusterID),
		clickhouse.Named("namespace", namespace),
		clickhouse.Named("days", days),
	)
	if err != nil {
		return nil, fmt.Errorf("query workload costs: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var podName string
		var gpuHours, avgUtil float64
		var gpuCount uint64
		if err := rows.Scan(&podName, &gpuHours, &avgUtil, &gpuCount); err != nil {
			return nil, fmt.Errorf("scan workload costs row: %w", err)
		}
		results = append(results, map[string]interface{}{
			"pod_name":        podName,
			"gpu_hours":       gpuHours,
			"avg_utilization": avgUtil,
			"gpu_count":       gpuCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workload costs: %w", err)
	}

	return results, nil
}

// GetGPUUtilization returns per-GPU utilization data grouped into 5-minute
// intervals for the given cluster over the specified number of hours.
func (s *ClickHouseStore) GetGPUUtilization(clusterID string, hours int) ([]map[string]interface{}, error) {
	ctx := context.Background()

	rows, err := s.conn.Query(ctx, `
		SELECT
			gpu_uuid,
			toStartOfFiveMinutes(timestamp)         AS bucket,
			avg(utilization_pct)                     AS avg_utilization,
			avg(memory_used)                         AS avg_memory_used,
			avg(power_watts)                         AS avg_power_watts,
			avg(temperature_c)                       AS avg_temperature,
			count()                                  AS sample_count
		FROM kubecostai.gpu_metrics
		WHERE cluster_id = @clusterID
		  AND timestamp >= now() - INTERVAL @hours HOUR
		GROUP BY gpu_uuid, bucket
		ORDER BY bucket ASC, gpu_uuid ASC
	`,
		clickhouse.Named("clusterID", clusterID),
		clickhouse.Named("hours", hours),
	)
	if err != nil {
		return nil, fmt.Errorf("query gpu utilization: %w", err)
	}
	defer rows.Close()

	var results []map[string]interface{}
	for rows.Next() {
		var gpuUUID string
		var bucket time.Time
		var avgUtil, avgMemUsed, avgPower, avgTemp float64
		var sampleCount uint64
		if err := rows.Scan(&gpuUUID, &bucket, &avgUtil, &avgMemUsed, &avgPower, &avgTemp, &sampleCount); err != nil {
			return nil, fmt.Errorf("scan gpu utilization row: %w", err)
		}
		results = append(results, map[string]interface{}{
			"gpu_uuid":         gpuUUID,
			"bucket":           bucket.Format(time.RFC3339),
			"avg_utilization":  avgUtil,
			"avg_memory_used":  avgMemUsed,
			"avg_power_watts":  avgPower,
			"avg_temperature":  avgTemp,
			"sample_count":     sampleCount,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate gpu utilization: %w", err)
	}

	return results, nil
}
