package watcher

import (
	corev1 "k8s.io/api/core/v1"
)

// Well-known label keys for instance type detection.
const (
	labelInstanceType     = "node.kubernetes.io/instance-type"
	labelInstanceTypeBeta = "beta.kubernetes.io/instance-type"
)

// Well-known label keys for spot / preemptible detection.
const (
	labelEKSCapacityType  = "eks.amazonaws.com/capacityType"
	labelGKESpot          = "cloud.google.com/gke-spot"
	labelGKEPreemptible   = "cloud.google.com/gke-preemptible"
)

// NodeInfo holds the subset of node metadata needed for cost attribution.
type NodeInfo struct {
	Name     string
	NodeType string // instance type (e.g. "p3.2xlarge")
	IsSpot   bool
	GPUCount int32
	Labels   map[string]string
}

// ExtractNodeInfo builds a NodeInfo from a Kubernetes Node object.
//
// Instance type is read from the standard label "node.kubernetes.io/instance-type",
// falling back to the beta label "beta.kubernetes.io/instance-type".
//
// Spot detection covers:
//   - EKS: label "eks.amazonaws.com/capacityType" == "SPOT"
//   - GKE: label "cloud.google.com/gke-spot" == "true"
//     or "cloud.google.com/gke-preemptible" == "true"
//
// GPU count is read from node.Status.Allocatable["nvidia.com/gpu"].
func ExtractNodeInfo(node *corev1.Node) NodeInfo {
	labels := node.Labels

	// Instance type.
	nodeType := labels[labelInstanceType]
	if nodeType == "" {
		nodeType = labels[labelInstanceTypeBeta]
	}

	// Spot / preemptible detection.
	isSpot := labels[labelEKSCapacityType] == "SPOT" ||
		labels[labelGKESpot] == "true" ||
		labels[labelGKEPreemptible] == "true"

	// GPU count from allocatable resources.
	var gpuCount int32
	if q, ok := node.Status.Allocatable[corev1.ResourceName(gpuResourceName)]; ok {
		gpuCount = int32(q.Value())
	}

	return NodeInfo{
		Name:     node.Name,
		NodeType: nodeType,
		IsSpot:   isSpot,
		GPUCount: gpuCount,
		Labels:   copyMap(labels),
	}
}
