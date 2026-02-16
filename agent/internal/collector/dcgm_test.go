package collector

import (
	"math"
	"testing"
)

const sampleDCGMOutput = `# HELP DCGM_FI_DEV_GPU_UTIL GPU utilization (in %).
# TYPE DCGM_FI_DEV_GPU_UTIL gauge
DCGM_FI_DEV_GPU_UTIL{gpu="0",UUID="GPU-aaaa-bbbb-cccc-dddd",device="nvidia0",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 75.0
DCGM_FI_DEV_GPU_UTIL{gpu="1",UUID="GPU-eeee-ffff-0000-1111",device="nvidia1",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 42.5
# HELP DCGM_FI_DEV_FB_USED Framebuffer memory used (in MiB).
# TYPE DCGM_FI_DEV_FB_USED gauge
DCGM_FI_DEV_FB_USED{gpu="0",UUID="GPU-aaaa-bbbb-cccc-dddd",device="nvidia0",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 8192
DCGM_FI_DEV_FB_USED{gpu="1",UUID="GPU-eeee-ffff-0000-1111",device="nvidia1",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 4096
# HELP DCGM_FI_DEV_FB_FREE Framebuffer memory free (in MiB).
# TYPE DCGM_FI_DEV_FB_FREE gauge
DCGM_FI_DEV_FB_FREE{gpu="0",UUID="GPU-aaaa-bbbb-cccc-dddd",device="nvidia0",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 32576
DCGM_FI_DEV_FB_FREE{gpu="1",UUID="GPU-eeee-ffff-0000-1111",device="nvidia1",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 36672
# HELP DCGM_FI_DEV_POWER_USAGE Power draw (in watts).
# TYPE DCGM_FI_DEV_POWER_USAGE gauge
DCGM_FI_DEV_POWER_USAGE{gpu="0",UUID="GPU-aaaa-bbbb-cccc-dddd",device="nvidia0",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 250.5
DCGM_FI_DEV_POWER_USAGE{gpu="1",UUID="GPU-eeee-ffff-0000-1111",device="nvidia1",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 180.3
# HELP DCGM_FI_DEV_GPU_TEMP GPU temperature (in C).
# TYPE DCGM_FI_DEV_GPU_TEMP gauge
DCGM_FI_DEV_GPU_TEMP{gpu="0",UUID="GPU-aaaa-bbbb-cccc-dddd",device="nvidia0",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 72.0
DCGM_FI_DEV_GPU_TEMP{gpu="1",UUID="GPU-eeee-ffff-0000-1111",device="nvidia1",modelName="NVIDIA A100-SXM4-40GB",Hostname="node-1"} 58.0
`

func TestParseDCGMMetrics(t *testing.T) {
	metrics, err := parseDCGMMetrics(sampleDCGMOutput)
	if err != nil {
		t.Fatalf("parseDCGMMetrics() returned error: %v", err)
	}
	if len(metrics) != 2 {
		t.Fatalf("parseDCGMMetrics() returned %d metrics, want 2", len(metrics))
	}

	// Build a map by UUID for easier assertions
	byUUID := make(map[string]GPUMetric)
	for _, m := range metrics {
		byUUID[m.GPUUUID] = m
	}

	// Verify GPU 0
	gpu0, ok := byUUID["GPU-aaaa-bbbb-cccc-dddd"]
	if !ok {
		t.Fatal("missing metric for GPU-aaaa-bbbb-cccc-dddd")
	}
	if gpu0.GPUIndex != 0 {
		t.Errorf("GPU0 index: got %d, want 0", gpu0.GPUIndex)
	}
	if !approxEqual(gpu0.Utilization, 75.0) {
		t.Errorf("GPU0 utilization: got %f, want 75.0", gpu0.Utilization)
	}
	// 8192 MiB = 8192 * 1024 * 1024 bytes
	wantUsed0 := uint64(8192) * 1024 * 1024
	if gpu0.MemoryUsedBytes != wantUsed0 {
		t.Errorf("GPU0 MemoryUsedBytes: got %d, want %d", gpu0.MemoryUsedBytes, wantUsed0)
	}
	// Total = used + free = (8192 + 32576) MiB = 40768 MiB
	wantTotal0 := uint64(8192+32576) * 1024 * 1024
	if gpu0.MemoryTotalBytes != wantTotal0 {
		t.Errorf("GPU0 MemoryTotalBytes: got %d, want %d", gpu0.MemoryTotalBytes, wantTotal0)
	}
	if !approxEqual(gpu0.PowerDrawWatts, 250.5) {
		t.Errorf("GPU0 PowerDrawWatts: got %f, want 250.5", gpu0.PowerDrawWatts)
	}
	if !approxEqual(gpu0.TemperatureCelsius, 72.0) {
		t.Errorf("GPU0 TemperatureCelsius: got %f, want 72.0", gpu0.TemperatureCelsius)
	}
	if gpu0.Timestamp.IsZero() {
		t.Error("GPU0 Timestamp should not be zero")
	}

	// Verify GPU 1
	gpu1, ok := byUUID["GPU-eeee-ffff-0000-1111"]
	if !ok {
		t.Fatal("missing metric for GPU-eeee-ffff-0000-1111")
	}
	if gpu1.GPUIndex != 1 {
		t.Errorf("GPU1 index: got %d, want 1", gpu1.GPUIndex)
	}
	if !approxEqual(gpu1.Utilization, 42.5) {
		t.Errorf("GPU1 utilization: got %f, want 42.5", gpu1.Utilization)
	}
	wantUsed1 := uint64(4096) * 1024 * 1024
	if gpu1.MemoryUsedBytes != wantUsed1 {
		t.Errorf("GPU1 MemoryUsedBytes: got %d, want %d", gpu1.MemoryUsedBytes, wantUsed1)
	}
	wantTotal1 := uint64(4096+36672) * 1024 * 1024
	if gpu1.MemoryTotalBytes != wantTotal1 {
		t.Errorf("GPU1 MemoryTotalBytes: got %d, want %d", gpu1.MemoryTotalBytes, wantTotal1)
	}
	if !approxEqual(gpu1.PowerDrawWatts, 180.3) {
		t.Errorf("GPU1 PowerDrawWatts: got %f, want 180.3", gpu1.PowerDrawWatts)
	}
	if !approxEqual(gpu1.TemperatureCelsius, 58.0) {
		t.Errorf("GPU1 TemperatureCelsius: got %f, want 58.0", gpu1.TemperatureCelsius)
	}
}

func TestParsePromLine(t *testing.T) {
	tests := []struct {
		name       string
		line       string
		wantName   string
		wantLabels map[string]string
		wantValue  float64
		wantErr    bool
	}{
		{
			name:     "GPU utilization line",
			line:     `DCGM_FI_DEV_GPU_UTIL{gpu="0",UUID="GPU-abc-123",device="nvidia0"} 75.0`,
			wantName: "DCGM_FI_DEV_GPU_UTIL",
			wantLabels: map[string]string{
				"gpu":    "0",
				"UUID":   "GPU-abc-123",
				"device": "nvidia0",
			},
			wantValue: 75.0,
			wantErr:   false,
		},
		{
			name:     "metric without labels",
			line:     `some_metric 42.5`,
			wantName: "some_metric",
			wantLabels: map[string]string{},
			wantValue: 42.5,
			wantErr:   false,
		},
		{
			name:    "comment line",
			line:    `# HELP DCGM_FI_DEV_GPU_UTIL GPU utilization`,
			wantErr: true,
		},
		{
			name:    "empty line",
			line:    ``,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, labels, value, err := parsePromLine(tt.line)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parsePromLine(%q) expected error, got nil", tt.line)
				}
				return
			}
			if err != nil {
				t.Fatalf("parsePromLine(%q) unexpected error: %v", tt.line, err)
			}
			if name != tt.wantName {
				t.Errorf("name: got %q, want %q", name, tt.wantName)
			}
			if len(labels) != len(tt.wantLabels) {
				t.Errorf("labels count: got %d, want %d", len(labels), len(tt.wantLabels))
			}
			for k, wantV := range tt.wantLabels {
				if gotV, ok := labels[k]; !ok || gotV != wantV {
					t.Errorf("labels[%q]: got %q, want %q", k, gotV, wantV)
				}
			}
			if !approxEqual(value, tt.wantValue) {
				t.Errorf("value: got %f, want %f", value, tt.wantValue)
			}
		})
	}
}

func TestParseDCGMMetricsEmpty(t *testing.T) {
	metrics, err := parseDCGMMetrics("")
	if err != nil {
		t.Fatalf("parseDCGMMetrics(\"\") returned error: %v", err)
	}
	if len(metrics) != 0 {
		t.Errorf("parseDCGMMetrics(\"\") returned %d metrics, want 0", len(metrics))
	}
}

func approxEqual(a, b float64) bool {
	return math.Abs(a-b) < 0.001
}
