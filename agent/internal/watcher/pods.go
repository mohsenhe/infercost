// Package watcher provides Kubernetes resource extraction for cost attribution.
package watcher

import (
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// gpuResourceName is the extended resource name used by the NVIDIA device plugin.
const gpuResourceName = "nvidia.com/gpu"

// PodSnapshot holds a point-in-time snapshot of a pod's resource requests,
// limits, and metadata for cost attribution.
type PodSnapshot struct {
	ClusterID          string
	PodName            string
	Namespace          string
	NodeName           string
	CPURequestMilli    int64
	CPULimitMilli      int64
	MemoryRequestBytes int64
	MemoryLimitBytes   int64
	GPURequest         int32
	GPULimit           int32
	Labels             map[string]string
	Annotations        map[string]string
	PodPhase           string
	StartTime          time.Time
	Timestamp          time.Time
}

// ExtractPodSnapshot builds a PodSnapshot from a Kubernetes Pod object.
// Resource quantities (CPU, memory, GPU) are summed across all containers.
func ExtractPodSnapshot(pod *corev1.Pod, clusterID string) PodSnapshot {
	var (
		cpuReq, cpuLim   int64
		memReq, memLim   int64
		gpuReq, gpuLim   int32
	)

	for _, c := range pod.Spec.Containers {
		cpuReq += milliValue(c.Resources.Requests, corev1.ResourceCPU)
		cpuLim += milliValue(c.Resources.Limits, corev1.ResourceCPU)
		memReq += byteValue(c.Resources.Requests, corev1.ResourceMemory)
		memLim += byteValue(c.Resources.Limits, corev1.ResourceMemory)
		gpuReq += gpuValue(c.Resources.Requests)
		gpuLim += gpuValue(c.Resources.Limits)
	}

	var startTime time.Time
	if pod.Status.StartTime != nil {
		startTime = pod.Status.StartTime.Time
	}

	return PodSnapshot{
		ClusterID:          clusterID,
		PodName:            pod.Name,
		Namespace:          pod.Namespace,
		NodeName:           pod.Spec.NodeName,
		CPURequestMilli:    cpuReq,
		CPULimitMilli:      cpuLim,
		MemoryRequestBytes: memReq,
		MemoryLimitBytes:   memLim,
		GPURequest:         gpuReq,
		GPULimit:           gpuLim,
		Labels:             copyMap(pod.Labels),
		Annotations:        copyMap(pod.Annotations),
		PodPhase:           string(pod.Status.Phase),
		StartTime:          startTime,
		Timestamp:          time.Now(),
	}
}

// milliValue returns the MilliValue of the named resource, or 0 if absent.
func milliValue(list corev1.ResourceList, name corev1.ResourceName) int64 {
	if list == nil {
		return 0
	}
	q, ok := list[name]
	if !ok {
		return 0
	}
	return q.MilliValue()
}

// byteValue returns the byte value of the named resource, or 0 if absent.
func byteValue(list corev1.ResourceList, name corev1.ResourceName) int64 {
	if list == nil {
		return 0
	}
	q, ok := list[name]
	if !ok {
		return 0
	}
	return q.Value()
}

// gpuValue returns the integer quantity of nvidia.com/gpu, or 0 if absent.
func gpuValue(list corev1.ResourceList) int32 {
	if list == nil {
		return 0
	}
	q, ok := list[corev1.ResourceName(gpuResourceName)]
	if !ok {
		return 0
	}
	return int32(q.Value())
}

// copyMap returns a shallow copy of the map, or nil if the input is nil.
func copyMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// Ensure resource import is used (the constant gpuResourceName references the
// resource package indirectly through corev1.ResourceList, but we import
// resource explicitly for clarity in helper functions).
var _ = resource.Quantity{}
