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
import type { NamespaceCost } from "@/types";

interface NamespaceCostsChartProps {
  data: NamespaceCost[];
  loading: boolean;
}

export function NamespaceCostsChart({
  data,
  loading,
}: NamespaceCostsChartProps) {
  const chartData = [...data]
    .sort((a, b) => b.gpu_hours - a.gpu_hours)
    .slice(0, 10);

  return (
    <Card>
      <CardHeader>
        <CardTitle>GPU Hours by Namespace</CardTitle>
      </CardHeader>
      <CardContent>
        {loading ? (
          <div className="h-[300px] w-full animate-pulse rounded bg-muted" />
        ) : chartData.length === 0 ? (
          <div className="flex h-[300px] items-center justify-center text-muted-foreground">
            No namespace data available
          </div>
        ) : (
          <ResponsiveContainer width="100%" height={300}>
            <BarChart data={chartData}>
              <CartesianGrid strokeDasharray="3 3" className="stroke-border" />
              <XAxis
                dataKey="namespace"
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
              />
              <YAxis
                className="text-xs"
                tick={{ fill: "hsl(var(--muted-foreground))" }}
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
                radius={[4, 4, 0, 0]}
                name="GPU Hours"
              />
            </BarChart>
          </ResponsiveContainer>
        )}
      </CardContent>
    </Card>
  );
}
