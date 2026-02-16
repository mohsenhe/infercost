import type {
  ClusterOverview,
  NamespaceCost,
  WorkloadCost,
  GPUUtilPoint,
} from "@/types";

const API_URL = process.env.NEXT_PUBLIC_API_URL ?? "";

async function fetchJSON<T>(path: string): Promise<T> {
  const res = await fetch(`${API_URL}${path}`);
  if (!res.ok) {
    throw new Error(`API error ${res.status}: ${res.statusText}`);
  }
  return res.json() as Promise<T>;
}

export function getClusterOverview(
  clusterId: string,
  days = 7
): Promise<ClusterOverview> {
  return fetchJSON<ClusterOverview>(
    `/api/v1/clusters/${clusterId}/overview?days=${days}`
  );
}

export function getNamespaceCosts(
  clusterId: string,
  days = 7
): Promise<NamespaceCost[]> {
  return fetchJSON<NamespaceCost[]>(
    `/api/v1/clusters/${clusterId}/namespaces?days=${days}`
  );
}

export function getWorkloadCosts(
  clusterId: string,
  namespace: string,
  days = 7
): Promise<WorkloadCost[]> {
  return fetchJSON<WorkloadCost[]>(
    `/api/v1/clusters/${encodeURIComponent(clusterId)}/namespaces/${encodeURIComponent(namespace)}/workloads?days=${days}`
  );
}

export function getGPUUtilization(
  clusterId: string,
  hours = 24
): Promise<GPUUtilPoint[]> {
  return fetchJSON<GPUUtilPoint[]>(
    `/api/v1/clusters/${clusterId}/gpu-utilization?hours=${hours}`
  );
}
