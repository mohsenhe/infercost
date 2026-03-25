"use client";

import {
  BarChart,
  Bar,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import type { WorkloadCost } from "@/types";

interface WorkloadCostsChartProps {
  data: WorkloadCost[];
  loading: boolean;
}

export function WorkloadCostsChart({
  data,
  loading,
}: WorkloadCostsChartProps) {
  const chartData = [...data].sort((a, b) => b.gpu_hours - a.gpu_hours);

  // Calculate dynamic height based on number of pods (minimum 200, 40px per bar)
  const chartHeight = Math.max(200, chartData.length * 40);

  return (
    <Card>
      <CardHeader>
        <CardTitle>GPU Hours by Workload</CardTitle>
      </CardHeader>
      <CardContent>
        {loading ? (
          <div className="h-[300px] w-full animate-pulse rounded bg-muted" />
        ) : chartData.length === 0 ? (
          <div className="flex h-[300px] items-center justify-center text-muted-foreground">
            No workload data available
          </div>
        ) : (
          <ResponsiveContainer width="100%" height={chartHeight}>
            <BarChart data={chartData} layout="vertical">
              <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
              <XAxis
                type="number"
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
              />
              <YAxis
                type="category"
                dataKey="pod_name"
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
                width={180}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: "hsl(var(--card))",
                  border: "1px solid hsl(var(--border))",
                  borderRadius: "var(--radius)",
                }}
                formatter={(value: number | undefined) => [
                  `${(value ?? 0).toFixed(1)} hours`,
                  "GPU Hours",
                ]}
              />
              <Bar
                dataKey="gpu_hours"
                fill="hsl(var(--chart-1))"
                radius={[0, 4, 4, 0]}
                name="GPU Hours"
              />
            </BarChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  );
}
