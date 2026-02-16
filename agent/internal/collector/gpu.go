// Package collector provides GPU metrics collection from various sources.
package collector

import (
	"fmt"
	"math/rand"
	"time"
)

// GPUMetric holds a single snapshot of GPU metrics for one device.
type GPUMetric struct {
	GPUIndex           int
	GPUUUID            string
	Utilization        float64
	MemoryUsedBytes    uint64
	MemoryTotalBytes   uint64
	PowerDrawWatts     float64
	TemperatureCelsius float64
	Timestamp          time.Time
}

// GPUCollector is the interface for collecting GPU metrics from a node.
type GPUCollector interface {
	// Collect returns the current metrics for all GPUs visible to this collector.
	Collect() ([]GPUMetric, error)
	// Close releases any resources held by the collector.
	Close() error
}

// Compile-time interface satisfaction checks.
var _ GPUCollector = (*MockCollector)(nil)

// MockCollector is a GPUCollector that returns synthetic metrics for testing.
type MockCollector struct {
	gpuCount int
}

// NewMockCollector creates a MockCollector that produces metrics for the given
// number of GPUs. Each call to Collect returns fresh, plausible values.
func NewMockCollector(gpuCount int) *MockCollector {
	return &MockCollector{gpuCount: gpuCount}
}

// Collect returns synthetic GPUMetrics with plausible values.
func (m *MockCollector) Collect() ([]GPUMetric, error) {
	now := time.Now()
	metrics := make([]GPUMetric, m.gpuCount)
	for i := 0; i < m.gpuCount; i++ {
		totalMiB := 40960 // 40 GiB, typical A100
		usedMiB := rand.Intn(totalMiB)
		metrics[i] = GPUMetric{
			GPUIndex:           i,
			GPUUUID:            fmt.Sprintf("GPU-%04x-%04x-%04x-%04x", rand.Intn(0xFFFF), rand.Intn(0xFFFF), rand.Intn(0xFFFF), rand.Intn(0xFFFF)),
			Utilization:        rand.Float64() * 100,                          // 0-100%
			MemoryUsedBytes:    uint64(usedMiB) * 1024 * 1024,                // convert MiB to bytes
			MemoryTotalBytes:   uint64(totalMiB) * 1024 * 1024,               // convert MiB to bytes
			PowerDrawWatts:     50 + rand.Float64()*350,                       // 50-400W
			TemperatureCelsius: 30 + rand.Float64()*60,                        // 30-90C
			Timestamp:          now,
		}
	}
	return metrics, nil
}

// Close is a no-op for MockCollector.
func (m *MockCollector) Close() error {
	return nil
}
