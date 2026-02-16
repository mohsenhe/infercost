package watcher

import (
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestExtractPodResources(t *testing.T) {
	startTime := metav1.Now()

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "train-job-0",
			Namespace: "ml-training",
			Labels: map[string]string{
				"app":  "trainer",
				"team": "ml-platform",
			},
			Annotations: map[string]string{
				"scheduler.alpha.kubernetes.io/name": "default-scheduler",
			},
		},
		Spec: corev1.PodSpec{
			NodeName: "gpu-node-1",
			Containers: []corev1.Container{
				{
					Name: "trainer",
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:                    resource.MustParse("2"),
							corev1.ResourceMemory:                 resource.MustParse("8Gi"),
							corev1.ResourceName("nvidia.com/gpu"): resource.MustParse("1"),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:                    resource.MustParse("4"),
							corev1.ResourceMemory:                 resource.MustParse("16Gi"),
							corev1.ResourceName("nvidia.com/gpu"): resource.MustParse("2"),
						},
					},
				},
				{
					Name: "sidecar",
					Resources: corev1.ResourceRequirements{
						Requests: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse("2"),
							corev1.ResourceMemory: resource.MustParse("8Gi"),
						},
						Limits: corev1.ResourceList{
							corev1.ResourceCPU:    resource.MustParse("2"),
							corev1.ResourceMemory: resource.MustParse("8Gi"),
						},
					},
				},
			},
		},
		Status: corev1.PodStatus{
			Phase:     corev1.PodRunning,
			StartTime: &startTime,
		},
	}

	snap := ExtractPodSnapshot(pod, "cluster-abc")

	// Verify metadata.
	if snap.ClusterID != "cluster-abc" {
		t.Errorf("ClusterID: got %q, want %q", snap.ClusterID, "cluster-abc")
	}
	if snap.PodName != "train-job-0" {
		t.Errorf("PodName: got %q, want %q", snap.PodName, "train-job-0")
	}
	if snap.Namespace != "ml-training" {
		t.Errorf("Namespace: got %q, want %q", snap.Namespace, "ml-training")
	}
	if snap.NodeName != "gpu-node-1" {
		t.Errorf("NodeName: got %q, want %q", snap.NodeName, "gpu-node-1")
	}
	if snap.PodPhase != "Running" {
		t.Errorf("PodPhase: got %q, want %q", snap.PodPhase, "Running")
	}

	// Verify summed CPU: 2 + 2 = 4 cores = 4000 milli.
	if snap.CPURequestMilli != 4000 {
		t.Errorf("CPURequestMilli: got %d, want 4000", snap.CPURequestMilli)
	}
	// Limits: 4 + 2 = 6 cores = 6000 milli.
	if snap.CPULimitMilli != 6000 {
		t.Errorf("CPULimitMilli: got %d, want 6000", snap.CPULimitMilli)
	}

	// Verify summed memory: 8Gi + 8Gi = 16Gi.
	expectedMemReq := int64(16) * 1024 * 1024 * 1024
	if snap.MemoryRequestBytes != expectedMemReq {
		t.Errorf("MemoryRequestBytes: got %d, want %d", snap.MemoryRequestBytes, expectedMemReq)
	}
	// Limits: 16Gi + 8Gi = 24Gi.
	expectedMemLim := int64(24) * 1024 * 1024 * 1024
	if snap.MemoryLimitBytes != expectedMemLim {
		t.Errorf("MemoryLimitBytes: got %d, want %d", snap.MemoryLimitBytes, expectedMemLim)
	}

	// Verify GPU: only the trainer container has GPUs.
	if snap.GPURequest != 1 {
		t.Errorf("GPURequest: got %d, want 1", snap.GPURequest)
	}
	if snap.GPULimit != 2 {
		t.Errorf("GPULimit: got %d, want 2", snap.GPULimit)
	}

	// Verify labels are copied.
	if snap.Labels["app"] != "trainer" {
		t.Errorf("Labels[app]: got %q, want %q", snap.Labels["app"], "trainer")
	}
	if snap.Labels["team"] != "ml-platform" {
		t.Errorf("Labels[team]: got %q, want %q", snap.Labels["team"], "ml-platform")
	}

	// Verify annotations are copied.
	if snap.Annotations["scheduler.alpha.kubernetes.io/name"] != "default-scheduler" {
		t.Errorf("Annotations: got %q, want %q",
			snap.Annotations["scheduler.alpha.kubernetes.io/name"], "default-scheduler")
	}

	// Verify start time.
	if !snap.StartTime.Equal(startTime.Time) {
		t.Errorf("StartTime: got %v, want %v", snap.StartTime, startTime.Time)
	}

	// Verify timestamp is recent.
	if time.Since(snap.Timestamp) > 5*time.Second {
		t.Errorf("Timestamp is too old: %v", snap.Timestamp)
	}

	// Verify label map is a copy, not a reference.
	pod.Labels["app"] = "mutated"
	if snap.Labels["app"] == "mutated" {
		t.Error("Labels map should be a copy, not a reference to the pod's labels")
	}
}

func TestExtractNodeInfo(t *testing.T) {
	tests := []struct {
		name       string
		node       *corev1.Node
		wantName   string
		wantType   string
		wantSpot   bool
		wantGPU    int32
	}{
		{
			name: "EKS spot node with GPUs",
			node: &corev1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name: "ip-10-0-1-42.ec2.internal",
					Labels: map[string]string{
						"node.kubernetes.io/instance-type": "p3.2xlarge",
						"eks.amazonaws.com/capacityType":   "SPOT",
					},
				},
				Status: corev1.NodeStatus{
					Allocatable: corev1.ResourceList{
						corev1.ResourceCPU:                    resource.MustParse("8"),
						corev1.ResourceMemory:                 resource.MustParse("61Gi"),
						corev1.ResourceName("nvidia.com/gpu"): resource.MustParse("1"),
					},
				},
			},
			wantName: "ip-10-0-1-42.ec2.internal",
			wantType: "p3.2xlarge",
			wantSpot: true,
			wantGPU:  1,
		},
		{
			name: "GKE spot node using gke-spot label",
			node: &corev1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name: "gke-cluster-gpu-pool-abc123",
					Labels: map[string]string{
						"node.kubernetes.io/instance-type": "n1-standard-8",
						"cloud.google.com/gke-spot":        "true",
					},
				},
				Status: corev1.NodeStatus{
					Allocatable: corev1.ResourceList{
						corev1.ResourceCPU:    resource.MustParse("8"),
						corev1.ResourceMemory: resource.MustParse("30Gi"),
					},
				},
			},
			wantName: "gke-cluster-gpu-pool-abc123",
			wantType: "n1-standard-8",
			wantSpot: true,
			wantGPU:  0,
		},
		{
			name: "GKE preemptible node",
			node: &corev1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name: "gke-cluster-preempt-pool-xyz",
					Labels: map[string]string{
						"node.kubernetes.io/instance-type":  "a2-highgpu-1g",
						"cloud.google.com/gke-preemptible": "true",
					},
				},
				Status: corev1.NodeStatus{
					Allocatable: corev1.ResourceList{
						corev1.ResourceName("nvidia.com/gpu"): resource.MustParse("1"),
					},
				},
			},
			wantName: "gke-cluster-preempt-pool-xyz",
			wantType: "a2-highgpu-1g",
			wantSpot: true,
			wantGPU:  1,
		},
		{
			name: "on-demand node with beta instance-type label",
			node: &corev1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name: "worker-1",
					Labels: map[string]string{
						"beta.kubernetes.io/instance-type":  "g5.xlarge",
						"eks.amazonaws.com/capacityType":    "ON_DEMAND",
					},
				},
				Status: corev1.NodeStatus{
					Allocatable: corev1.ResourceList{
						corev1.ResourceName("nvidia.com/gpu"): resource.MustParse("4"),
					},
				},
			},
			wantName: "worker-1",
			wantType: "g5.xlarge",
			wantSpot: false,
			wantGPU:  4,
		},
		{
			name: "node with no labels",
			node: &corev1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name:   "bare-node",
					Labels: map[string]string{},
				},
				Status: corev1.NodeStatus{
					Allocatable: corev1.ResourceList{},
				},
			},
			wantName: "bare-node",
			wantType: "",
			wantSpot: false,
			wantGPU:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := ExtractNodeInfo(tt.node)

			if info.Name != tt.wantName {
				t.Errorf("Name: got %q, want %q", info.Name, tt.wantName)
			}
			if info.NodeType != tt.wantType {
				t.Errorf("NodeType: got %q, want %q", info.NodeType, tt.wantType)
			}
			if info.IsSpot != tt.wantSpot {
				t.Errorf("IsSpot: got %v, want %v", info.IsSpot, tt.wantSpot)
			}
			if info.GPUCount != tt.wantGPU {
				t.Errorf("GPUCount: got %d, want %d", info.GPUCount, tt.wantGPU)
			}
			// Labels should be a copy.
			if len(tt.node.Labels) > 0 {
				for k := range tt.node.Labels {
					tt.node.Labels[k] = "mutated"
					break
				}
				for k, v := range info.Labels {
					if v == "mutated" {
						t.Errorf("Labels[%q] should not reflect mutation of source node", k)
					}
				}
			}
		})
	}
}

func TestGetHourlyCost(t *testing.T) {
	tests := []struct {
		instanceType string
		isSpot       bool
		wantPrice    float64
	}{
		{"p3.2xlarge", false, 3.06},
		{"p3.2xlarge", true, 3.06 * 0.3},
		{"g5.xlarge", false, 1.006},
		{"g5.xlarge", true, 1.006 * 0.3},
		{"unknown-instance", false, 0},
		{"unknown-instance", true, 0},
	}

	for _, tt := range tests {
		t.Run(tt.instanceType, func(t *testing.T) {
			got := GetHourlyCost(tt.instanceType, tt.isSpot)
			// Use a small epsilon for floating-point comparison.
			diff := got - tt.wantPrice
			if diff < -0.001 || diff > 0.001 {
				t.Errorf("GetHourlyCost(%q, %v): got %.4f, want %.4f",
					tt.instanceType, tt.isSpot, got, tt.wantPrice)
			}
		})
	}
}
