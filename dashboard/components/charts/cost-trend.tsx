"use client";

import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from "recharts";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import type { GPUUtilPoint } from "@/types";

interface CostTrendChartProps {
  data: GPUUtilPoint[];
  loading: boolean;
}

export function CostTrendChart({ data, loading }: CostTrendChartProps) {
  // Group points by timestamp (average across GPUs per timestamp)
  const grouped = data.reduce<
    Record<string, { utilSum: number; memSum: number; count: number }>
  >((acc, point) => {
    const ts = point.timestamp;
    if (!acc[ts]) {
      acc[ts] = { utilSum: 0, memSum: 0, count: 0 };
    }
    acc[ts].utilSum += point.avg_utilization;
    acc[ts].memSum += point.avg_memory;
    acc[ts].count += 1;
    return acc;
  }, {});

  const chartData = Object.entries(grouped)
    .map(([timestamp, agg]) => ({
      timestamp,
      label: new Date(timestamp).toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
      }),
      utilization: Math.round((agg.utilSum / agg.count) * 10) / 10,
      memory: Math.round((agg.memSum / agg.count) * 10) / 10,
    }))
    .sort(
      (a, b) =>
        new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime()
    );

  return (
    <Card>
      <CardHeader>
        <CardTitle>GPU Utilization Trend</CardTitle>
      </CardHeader>
      <CardContent>
        {loading ? (
          <div className="h-[300px] w-full animate-pulse rounded bg-muted" />
        ) : chartData.length === 0 ? (
          <div className="flex h-[300px] items-center justify-center text-muted-foreground">
            No utilization data available
          </div>
        ) : (
          <ResponsiveContainer width="100%" height={300}>
            <LineChart data={chartData}>
              <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
              <XAxis
                dataKey="label"
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
              />
              <YAxis
                domain={[0, 100]}
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
              />
              <Tooltip
                contentStyle={{
                  backgroundColor: "hsl(var(--card))",
                  border: "1px solid hsl(var(--border))",
                  borderRadius: "var(--radius)",
                }}
              />
              <Legend />
              <Line
                type="monotone"
                dataKey="utilization"
                stroke="hsl(var(--chart-1))"
                name="GPU Utilization %"
                strokeWidth={2}
                dot={false}
              />
              <Line
                type="monotone"
                dataKey="memory"
                stroke="hsl(var(--chart-2))"
                name="GPU Memory %"
                strokeWidth={2}
                dot={false}
              />
            </LineChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  );
}
