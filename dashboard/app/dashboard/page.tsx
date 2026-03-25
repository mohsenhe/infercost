"use client";

import { useEffect, useState } from "react";
import { Download } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { OverviewCards } from "@/components/overview-cards";
import { NamespaceCostsChart } from "@/components/charts/namespace-costs";
import { CostTrendChart } from "@/components/charts/cost-trend";
import { GPUHeatmap } from "@/components/charts/gpu-heatmap";
import {
  getClusterOverview,
  getNamespaceCosts,
  getGPUUtilization,
} from "@/lib/api";
import { exportToCSV } from "@/lib/csv-export";
import { BudgetAlerts } from "@/components/budget-alerts";
import type {
  ClusterOverview,
  NamespaceCost,
  GPUUtilPoint,
  BudgetAlert,
} from "@/types";

const DEFAULT_CLUSTER = "default";

const DEMO_ALERTS: BudgetAlert[] = [
  {
    id: "alert-1",
    severity: "critical",
    message:
      'Namespace "ml-training" exceeded $5,000/week budget (currently $6,230)',
    namespace: "ml-training",
    current_spend: 6230,
    threshold: 5000,
    triggered_at: new Date(Date.now() - 2 * 60 * 60 * 1000).toISOString(), // 2 hours ago
  },
  {
    id: "alert-2",
    severity: "warning",
    message:
      'Namespace "inference" at 85% of $3,000/week budget (currently $2,550)',
    namespace: "inference",
    current_spend: 2550,
    threshold: 3000,
    triggered_at: new Date(Date.now() - 5 * 60 * 60 * 1000).toISOString(), // 5 hours ago
  },
  {
    id: "alert-3",
    severity: "warning",
    message:
      'Daily spend 2.3x rolling average for "dev-experiments"',
    namespace: "dev-experiments",
    current_spend: 1840,
    threshold: 800,
    triggered_at: new Date(Date.now() - 45 * 60 * 1000).toISOString(), // 45 minutes ago
  },
];

export default function DashboardPage() {
  const [overview, setOverview] = useState<ClusterOverview | null>(null);
  const [namespaces, setNamespaces] = useState<NamespaceCost[]>([]);
  const [utilization, setUtilization] = useState<GPUUtilPoint[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function fetchData() {
      setLoading(true);
      setError(null);
      try {
        const [overviewData, namespaceData, utilData] = await Promise.all([
          getClusterOverview(DEFAULT_CLUSTER),
          getNamespaceCosts(DEFAULT_CLUSTER),
          getGPUUtilization(DEFAULT_CLUSTER),
        ]);
        setOverview(overviewData);
        setNamespaces(namespaceData);
        setUtilization(utilData);
      } catch (err) {
        console.error("Failed to fetch dashboard data:", err);
        setError(
          err instanceof Error ? err.message : "Failed to load dashboard data"
        );
      } finally {
        setLoading(false);
      }
    }

    fetchData();
  }, []);

  return (
    <div className="space-y-6">
      <div className="flex items-start justify-between">
        <div>
          <h1 className="text-3xl font-bold tracking-tight">
            Cluster Overview
          </h1>
          <p className="text-muted-foreground">
            GPU usage and cost attribution for your Kubernetes cluster.
          </p>
        </div>
        <Button
          variant="outline"
          size="sm"
          disabled={loading}
          onClick={() => {
            const rows = namespaces.map((ns) => ({
              namespace: ns.namespace,
              gpu_hours: ns.gpu_hours,
              avg_utilization: ns.avg_utilization,
              pod_count: ns.pod_count,
            }));
            const date = new Date().toISOString().slice(0, 10);
            exportToCSV(rows, `kubecostai-namespaces-${date}.csv`);
          }}
        >
          <Download className="size-4" />
          Export CSV
        </Button>
      </div>

      {error && (
        <div className="rounded-lg border border-destructive/50 bg-destructive/10 p-4 text-sm text-destructive">
          {error}
        </div>
      )}

      <OverviewCards data={overview} loading={loading} />

      <div className="grid gap-6 lg:grid-cols-2">
        <NamespaceCostsChart data={namespaces} loading={loading} />
        <CostTrendChart data={utilization} loading={loading} />
      </div>

      <GPUHeatmap data={utilization} loading={loading} />

      <Card>
        <CardHeader>
          <CardTitle>Budget Alerts</CardTitle>
        </CardHeader>
        <CardContent>
          <BudgetAlerts alerts={DEMO_ALERTS} />
        </CardContent>
      </Card>
    </div>
  );
}
