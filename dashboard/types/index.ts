export interface ClusterOverview {
  cluster_id: string;
  period_days: number;
  total_gpu_hours: number;
  avg_utilization: number;
  estimated_cost: number;
}

export interface NamespaceCost {
  namespace: string;
  gpu_hours: number;
  avg_utilization: number;
  pod_count: number;
}

export interface WorkloadCost {
  pod_name: string;
  gpu_hours: number;
  avg_utilization: number;
}

export interface GPUUtilPoint {
  gpu_uuid: string;
  timestamp: string;
  avg_utilization: number;
  avg_memory: number;
}

export interface BudgetAlert {
  id: string;
  severity: "warning" | "critical";
  message: string;
  namespace: string;
  current_spend: number;
  threshold: number;
  triggered_at: string;
}
