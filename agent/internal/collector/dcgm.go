package collector

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Compile-time interface satisfaction check.
var _ GPUCollector = (*DCGMCollector)(nil)

// DCGMCollector collects GPU metrics by scraping a DCGM exporter Prometheus
// endpoint (e.g., http://localhost:9400/metrics).
type DCGMCollector struct {
	endpoint string
	client   *http.Client
}

// NewDCGMCollector creates a collector that scrapes the given DCGM exporter
// endpoint URL. The URL should include the scheme and host (e.g.,
// "http://localhost:9400"). The /metrics path is appended automatically.
func NewDCGMCollector(endpoint string) *DCGMCollector {
	return &DCGMCollector{
		endpoint: strings.TrimRight(endpoint, "/"),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Collect scrapes the DCGM exporter /metrics endpoint, parses the Prometheus
// text output, and returns one GPUMetric per GPU found.
func (d *DCGMCollector) Collect() ([]GPUMetric, error) {
	resp, err := d.client.Get(d.endpoint + "/metrics")
	if err != nil {
		return nil, fmt.Errorf("dcgm: scrape failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("dcgm: unexpected status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("dcgm: reading body: %w", err)
	}

	return parseDCGMMetrics(string(body))
}

// Close releases resources. For DCGMCollector this closes idle HTTP connections.
func (d *DCGMCollector) Close() error {
	d.client.CloseIdleConnections()
	return nil
}

// dcgmMetricNames are the DCGM metric names we care about.
var dcgmMetricNames = map[string]bool{
	"DCGM_FI_DEV_GPU_UTIL":    true,
	"DCGM_FI_DEV_FB_USED":     true,
	"DCGM_FI_DEV_FB_FREE":     true,
	"DCGM_FI_DEV_POWER_USAGE": true,
	"DCGM_FI_DEV_GPU_TEMP":    true,
}

// gpuData is an intermediate struct used while assembling metrics per GPU.
type gpuData struct {
	gpuIndex    int
	uuid        string
	utilization *float64
	fbUsedMiB   *float64
	fbFreeMiB   *float64
	powerWatts  *float64
	tempC       *float64
}

// parseDCGMMetrics parses a full Prometheus text-format response from the
// DCGM exporter and returns one GPUMetric per unique GPU UUID found.
func parseDCGMMetrics(body string) ([]GPUMetric, error) {
	gpus := make(map[string]*gpuData) // keyed by UUID

	lines := strings.Split(body, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		name, labels, value, err := parsePromLine(line)
		if err != nil {
			continue // skip unparseable lines
		}

		if !dcgmMetricNames[name] {
			continue
		}

		uuid := labels["UUID"]
		if uuid == "" {
			continue
		}

		gd, ok := gpus[uuid]
		if !ok {
			gpuIdx := 0
			if idxStr, exists := labels["gpu"]; exists {
				if parsed, e := strconv.Atoi(idxStr); e == nil {
					gpuIdx = parsed
				}
			}
			gd = &gpuData{
				gpuIndex: gpuIdx,
				uuid:     uuid,
			}
			gpus[uuid] = gd
		}

		switch name {
		case "DCGM_FI_DEV_GPU_UTIL":
			gd.utilization = &value
		case "DCGM_FI_DEV_FB_USED":
			gd.fbUsedMiB = &value
		case "DCGM_FI_DEV_FB_FREE":
			gd.fbFreeMiB = &value
		case "DCGM_FI_DEV_POWER_USAGE":
			gd.powerWatts = &value
		case "DCGM_FI_DEV_GPU_TEMP":
			gd.tempC = &value
		}
	}

	now := time.Now()
	result := make([]GPUMetric, 0, len(gpus))
	for _, gd := range gpus {
		m := GPUMetric{
			GPUIndex:  gd.gpuIndex,
			GPUUUID:   gd.uuid,
			Timestamp: now,
		}
		if gd.utilization != nil {
			m.Utilization = *gd.utilization
		}
		if gd.fbUsedMiB != nil {
			m.MemoryUsedBytes = uint64(*gd.fbUsedMiB) * 1024 * 1024
		}
		// Total = used + free
		if gd.fbUsedMiB != nil && gd.fbFreeMiB != nil {
			totalMiB := uint64(*gd.fbUsedMiB) + uint64(*gd.fbFreeMiB)
			m.MemoryTotalBytes = totalMiB * 1024 * 1024
		}
		if gd.powerWatts != nil {
			m.PowerDrawWatts = *gd.powerWatts
		}
		if gd.tempC != nil {
			m.TemperatureCelsius = *gd.tempC
		}
		result = append(result, m)
	}

	// Sort by GPU index for deterministic output.
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].GPUIndex < result[i].GPUIndex {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result, nil
}

// parsePromLine parses a single Prometheus metric line in the form:
//
//	metric_name{label1="value1",label2="value2"} 123.45
//
// It returns the metric name, a map of labels, the numeric value, and an error.
// Comment lines (starting with #) and empty lines return an error.
func parsePromLine(line string) (string, map[string]string, float64, error) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return "", nil, 0, fmt.Errorf("not a metric line")
	}

	labels := make(map[string]string)

	// Find where the value starts (last space-separated token)
	// Format: name{labels} value  OR  name value
	var namePart string
	var valueStr string

	braceIdx := strings.Index(line, "{")
	if braceIdx >= 0 {
		// Has labels
		closeBrace := strings.Index(line, "}")
		if closeBrace < 0 {
			return "", nil, 0, fmt.Errorf("malformed line: missing closing brace")
		}

		namePart = line[:braceIdx]
		labelStr := line[braceIdx+1 : closeBrace]
		valueStr = strings.TrimSpace(line[closeBrace+1:])

		// Parse labels: key="value",key="value"
		if labelStr != "" {
			if err := parseLabels(labelStr, labels); err != nil {
				return "", nil, 0, err
			}
		}
	} else {
		// No labels
		parts := strings.Fields(line)
		if len(parts) < 2 {
			return "", nil, 0, fmt.Errorf("malformed line: expected name and value")
		}
		namePart = parts[0]
		valueStr = parts[1]
	}

	value, err := strconv.ParseFloat(valueStr, 64)
	if err != nil {
		return "", nil, 0, fmt.Errorf("parsing value %q: %w", valueStr, err)
	}

	return namePart, labels, value, nil
}

// parseLabels parses a Prometheus label string like:
// key1="value1",key2="value2"
func parseLabels(s string, labels map[string]string) error {
	// We need to handle commas inside quoted values carefully.
	// Walk through character by character.
	i := 0
	for i < len(s) {
		// Skip whitespace
		for i < len(s) && s[i] == ' ' {
			i++
		}
		if i >= len(s) {
			break
		}

		// Read key
		eqIdx := strings.Index(s[i:], "=")
		if eqIdx < 0 {
			return fmt.Errorf("malformed label: no '=' found at position %d", i)
		}
		key := strings.TrimSpace(s[i : i+eqIdx])
		i += eqIdx + 1

		// Expect opening quote
		if i >= len(s) || s[i] != '"' {
			return fmt.Errorf("malformed label: expected '\"' after '=' for key %q", key)
		}
		i++ // skip opening quote

		// Read value until closing quote
		var value strings.Builder
		for i < len(s) && s[i] != '"' {
			if s[i] == '\\' && i+1 < len(s) {
				value.WriteByte(s[i+1])
				i += 2
			} else {
				value.WriteByte(s[i])
				i++
			}
		}
		if i >= len(s) {
			return fmt.Errorf("malformed label: unterminated string for key %q", key)
		}
		i++ // skip closing quote

		labels[key] = value.String()

		// Skip comma separator
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
	return nil
}
