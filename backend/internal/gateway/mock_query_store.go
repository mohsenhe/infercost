package gateway

import (
	"fmt"
	"math"
	"time"
)

// MockQueryStore returns demo data for the dashboard when ClickHouse is unavailable.
type MockQueryStore struct{}

func (m *MockQueryStore) GetClusterOverview(clusterID string, days int) (map[string]interface{}, error) {
	return map[string]interface{}{
		"cluster_id":      clusterID,
		"period_days":     days,
		"total_gpu_hours": 1847.3,
		"avg_utilization": 34.7,
		"estimated_cost":  12450.80,
	}, nil
}

func (m *MockQueryStore) GetNamespaceCosts(clusterID string, days int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"namespace": "ml-training", "gpu_hours": 892.1, "avg_utilization": 67.3, "pod_count": 12},
		{"namespace": "inference", "gpu_hours": 534.2, "avg_utilization": 41.2, "pod_count": 8},
		{"namespace": "fine-tuning", "gpu_hours": 245.0, "avg_utilization": 28.5, "pod_count": 4},
		{"namespace": "dev-experiments", "gpu_hours": 112.8, "avg_utilization": 15.1, "pod_count": 6},
		{"namespace": "staging", "gpu_hours": 63.2, "avg_utilization": 8.9, "pod_count": 3},
	}, nil
}

func (m *MockQueryStore) GetWorkloadCosts(clusterID, namespace string, days int) ([]map[string]interface{}, error) {
	return []map[string]interface{}{
		{"pod_name": fmt.Sprintf("%s-worker-0", namespace), "gpu_hours": 320.5, "avg_utilization": 72.1},
		{"pod_name": fmt.Sprintf("%s-worker-1", namespace), "gpu_hours": 285.3, "avg_utilization": 65.8},
		{"pod_name": fmt.Sprintf("%s-scheduler", namespace), "gpu_hours": 142.0, "avg_utilization": 38.4},
	}, nil
}

func (m *MockQueryStore) GetGPUUtilization(clusterID string, hours int) ([]map[string]interface{}, error) {
	now := time.Now()
	points := make([]map[string]interface{}, 0, hours)
	for i := hours; i > 0; i-- {
		t := now.Add(-time.Duration(i) * time.Hour)
		// Simulate a daily pattern with some variation
		hourOfDay := t.Hour()
		baseUtil := 30.0 + 25.0*math.Sin(float64(hourOfDay-6)*math.Pi/12.0)
		if baseUtil < 10 {
			baseUtil = 10
		}
		points = append(points, map[string]interface{}{
			"gpu_uuid":        "GPU-demo-0000-0000",
			"timestamp":       t.UTC().Format(time.RFC3339),
			"avg_utilization": math.Round(baseUtil*10) / 10,
			"avg_memory":      math.Round((baseUtil*0.8+5)*10) / 10,
		})
	}
	return points, nil
}
