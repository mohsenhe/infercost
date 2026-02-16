"use client";

import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import type { ClusterOverview } from "@/types";

interface OverviewCardsProps {
  data: ClusterOverview | null;
  loading: boolean;
}

export function OverviewCards({ data, loading }: OverviewCardsProps) {
  const cards = [
    {
      title: "Total GPU Hours",
      value: data ? data.total_gpu_hours.toFixed(1) : "--",
      description: `Last ${data?.period_days ?? 7} days`,
    },
    {
      title: "Avg Utilization",
      value: data ? `${data.avg_utilization.toFixed(1)}%` : "--",
      description: "Across all GPUs",
    },
    {
      title: "Estimated Cost",
      value: data ? `$${data.estimated_cost.toLocaleString()}` : "--",
      description: `Last ${data?.period_days ?? 7} days`,
    },
  ];

  return (
    <div className="grid gap-4 md:grid-cols-3">
      {cards.map((card) => (
        <Card key={card.title}>
          <CardHeader>
            <CardTitle className="text-sm font-medium text-muted-foreground">
              {card.title}
            </CardTitle>
          </CardHeader>
          <CardContent>
            {loading ? (
              <div className="h-8 w-24 animate-pulse rounded bg-muted" />
            ) : (
              <>
                <p className="text-2xl font-bold">{card.value}</p>
                <p className="text-xs text-muted-foreground mt-1">
                  {card.description}
                </p>
              </>
            )}
          </CardContent>
        </Card>
      ))}
    </div>
  );
}
