package collector

import (
	"testing"
	"time"
)

func TestGPUMetricFields(t *testing.T) {
	now := time.Now()
	m := GPUMetric{
		GPUIndex:           0,
		GPUUUID:            "GPU-abc-123",
		Utilization:        75.5,
		MemoryUsedBytes:    8 * 1024 * 1024 * 1024, // 8 GiB
		MemoryTotalBytes:   16 * 1024 * 1024 * 1024, // 16 GiB
		PowerDrawWatts:     250.0,
		TemperatureCelsius: 65.0,
		Timestamp:          now,
	}

	if m.GPUIndex != 0 {
		t.Errorf("GPUIndex: got %d, want 0", m.GPUIndex)
	}
	if m.GPUUUID != "GPU-abc-123" {
		t.Errorf("GPUUUID: got %q, want %q", m.GPUUUID, "GPU-abc-123")
	}
	if m.Utilization < 0 || m.Utilization > 100 {
		t.Errorf("Utilization out of range [0,100]: %f", m.Utilization)
	}
	if m.MemoryUsedBytes > m.MemoryTotalBytes {
		t.Errorf("MemoryUsedBytes (%d) > MemoryTotalBytes (%d)", m.MemoryUsedBytes, m.MemoryTotalBytes)
	}
	if m.PowerDrawWatts < 0 {
		t.Errorf("PowerDrawWatts negative: %f", m.PowerDrawWatts)
	}
	if m.TemperatureCelsius < 0 || m.TemperatureCelsius > 120 {
		t.Errorf("TemperatureCelsius out of range [0,120]: %f", m.TemperatureCelsius)
	}
	if m.Timestamp.IsZero() {
		t.Error("Timestamp should not be zero")
	}
	if !m.Timestamp.Equal(now) {
		t.Errorf("Timestamp: got %v, want %v", m.Timestamp, now)
	}
}

func TestMockCollectorReturnsMetrics(t *testing.T) {
	gpuCount := 4
	mc := NewMockCollector(gpuCount)

	metrics, err := mc.Collect()
	if err != nil {
		t.Fatalf("Collect() returned error: %v", err)
	}
	if len(metrics) != gpuCount {
		t.Fatalf("Collect() returned %d metrics, want %d", len(metrics), gpuCount)
	}

	seenUUIDs := make(map[string]bool)
	for i, m := range metrics {
		// Verify GPU index matches position
		if m.GPUIndex != i {
			t.Errorf("metrics[%d].GPUIndex = %d, want %d", i, m.GPUIndex, i)
		}

		// Verify UUID is non-empty and unique
		if m.GPUUUID == "" {
			t.Errorf("metrics[%d].GPUUUID is empty", i)
		}
		if seenUUIDs[m.GPUUUID] {
			t.Errorf("metrics[%d].GPUUUID %q is duplicate", i, m.GPUUUID)
		}
		seenUUIDs[m.GPUUUID] = true

		// Verify UUID starts with "GPU-"
		if len(m.GPUUUID) < 4 || m.GPUUUID[:4] != "GPU-" {
			t.Errorf("metrics[%d].GPUUUID %q does not start with GPU-", i, m.GPUUUID)
		}

		// Verify plausible ranges
		if m.Utilization < 0 || m.Utilization > 100 {
			t.Errorf("metrics[%d].Utilization = %f, want [0, 100]", i, m.Utilization)
		}
		if m.MemoryUsedBytes > m.MemoryTotalBytes {
			t.Errorf("metrics[%d].MemoryUsedBytes (%d) > MemoryTotalBytes (%d)", i, m.MemoryUsedBytes, m.MemoryTotalBytes)
		}
		if m.MemoryTotalBytes == 0 {
			t.Errorf("metrics[%d].MemoryTotalBytes is zero", i)
		}
		if m.PowerDrawWatts < 0 || m.PowerDrawWatts > 500 {
			t.Errorf("metrics[%d].PowerDrawWatts = %f, want [0, 500]", i, m.PowerDrawWatts)
		}
		if m.TemperatureCelsius < 20 || m.TemperatureCelsius > 100 {
			t.Errorf("metrics[%d].TemperatureCelsius = %f, want [20, 100]", i, m.TemperatureCelsius)
		}
		if m.Timestamp.IsZero() {
			t.Errorf("metrics[%d].Timestamp is zero", i)
		}
	}

	// Verify Close works without error
	if err := mc.Close(); err != nil {
		t.Errorf("Close() returned error: %v", err)
	}
}

func TestMockCollectorZeroGPUs(t *testing.T) {
	mc := NewMockCollector(0)
	metrics, err := mc.Collect()
	if err != nil {
		t.Fatalf("Collect() returned error: %v", err)
	}
	if len(metrics) != 0 {
		t.Errorf("Collect() returned %d metrics, want 0", len(metrics))
	}
}
