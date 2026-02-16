"use client";

import { Fragment, useMemo, useState } from "react";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import type { GPUUtilPoint } from "@/types";

interface GPUHeatmapProps {
  data: GPUUtilPoint[];
  loading: boolean;
}

interface HeatmapCell {
  gpu_uuid: string;
  timestamp: string;
  avg_utilization: number;
  avg_memory: number;
  label: string;
}

/** Return a Tailwind background class based on utilization percentage. */
function utilizationColorClass(utilization: number): string {
  if (utilization < 20) return "bg-green-500";
  if (utilization < 50) return "bg-yellow-500";
  if (utilization < 80) return "bg-orange-500";
  return "bg-red-500";
}

/** Return a human-readable label for the utilization band. */
function utilizationBandLabel(utilization: number): string {
  if (utilization < 20) return "Low / Idle";
  if (utilization < 50) return "Moderate";
  if (utilization < 80) return "Good";
  return "Saturated";
}

/** Truncate a GPU UUID for display (first 12 chars). */
function truncateUUID(uuid: string): string {
  return uuid.length > 16 ? `${uuid.slice(0, 12)}...` : uuid;
}

/** Format an ISO timestamp to HH:mm. */
function formatTime(timestamp: string): string {
  const d = new Date(timestamp);
  return d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
}

export function GPUHeatmap({ data, loading }: GPUHeatmapProps) {
  const [tooltip, setTooltip] = useState<{
    cell: HeatmapCell;
    x: number;
    y: number;
  } | null>(null);

  const { gpuIds, timeColumns, cellMap } = useMemo(() => {
    // Collect unique GPU UUIDs and timestamps
    const gpuSet = new Set<string>();
    const timeSet = new Set<string>();
    const map = new Map<string, HeatmapCell>();

    for (const point of data) {
      gpuSet.add(point.gpu_uuid);
      timeSet.add(point.timestamp);

      const key = `${point.gpu_uuid}|${point.timestamp}`;
      map.set(key, {
        gpu_uuid: point.gpu_uuid,
        timestamp: point.timestamp,
        avg_utilization: point.avg_utilization,
        avg_memory: point.avg_memory,
        label: formatTime(point.timestamp),
      });
    }

    // Sort GPU UUIDs alphabetically
    const gpuIds = Array.from(gpuSet).sort();

    // Sort time columns chronologically
    const timeColumns = Array.from(timeSet).sort(
      (a, b) => new Date(a).getTime() - new Date(b).getTime()
    );

    return { gpuIds, timeColumns, cellMap: map };
  }, [data]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>GPU Utilization Heatmap</CardTitle>
      </CardHeader>
      <CardContent>
        {loading ? (
          <div className="space-y-3">
            {/* Skeleton: header row */}
            <div className="h-5 w-full animate-pulse rounded bg-muted" />
            {/* Skeleton: data rows */}
            <div className="h-10 w-full animate-pulse rounded bg-muted" />
            <div className="h-10 w-full animate-pulse rounded bg-muted" />
            <div className="h-10 w-full animate-pulse rounded bg-muted" />
          </div>
        ) : gpuIds.length === 0 || timeColumns.length === 0 ? (
          <div className="flex h-[200px] items-center justify-center text-muted-foreground">
            No GPU utilization data available
          </div>
        ) : (
          <div className="relative">
            {/* Scrollable container for wide heatmaps */}
            <div className="overflow-x-auto">
              <div
                className="grid gap-px"
                style={{
                  gridTemplateColumns: `minmax(120px, auto) repeat(${timeColumns.length}, minmax(36px, 1fr))`,
                }}
              >
                {/* Top-left corner (empty) */}
                <div className="sticky left-0 z-10 bg-card" />

                {/* Column headers: time labels */}
                {timeColumns.map((ts) => (
                  <div
                    key={ts}
                    className="px-1 py-1 text-center text-[10px] font-medium text-muted-foreground leading-tight"
                  >
                    {formatTime(ts)}
                  </div>
                ))}

                {/* Data rows */}
                {gpuIds.map((gpuId) => (
                  <Fragment key={gpuId}>
                    {/* Row label: truncated GPU UUID */}
                    <div
                      className="sticky left-0 z-10 flex items-center bg-card pr-2 text-xs font-mono text-muted-foreground truncate"
                      title={gpuId}
                    >
                      {truncateUUID(gpuId)}
                    </div>

                    {/* Heatmap cells */}
                    {timeColumns.map((ts) => {
                      const cellKey = `${gpuId}|${ts}`;
                      const cell = cellMap.get(cellKey);
                      const util = cell?.avg_utilization ?? 0;

                      return (
                        <div
                          key={cellKey}
                          className={`h-8 rounded-sm transition-opacity hover:opacity-80 cursor-pointer ${utilizationColorClass(util)}`}
                          onMouseEnter={(e) => {
                            if (cell) {
                              const rect =
                                e.currentTarget.getBoundingClientRect();
                              setTooltip({
                                cell,
                                x: rect.left + rect.width / 2,
                                y: rect.top,
                              });
                            }
                          }}
                          onMouseLeave={() => setTooltip(null)}
                        />
                      );
                    })}
                  </Fragment>
                ))}
              </div>
            </div>

            {/* Legend */}
            <div className="mt-4 flex items-center gap-4 text-xs text-muted-foreground">
              <span className="font-medium">Utilization:</span>
              <div className="flex items-center gap-1">
                <div className="h-3 w-3 rounded-sm bg-green-500" />
                <span>0-20%</span>
              </div>
              <div className="flex items-center gap-1">
                <div className="h-3 w-3 rounded-sm bg-yellow-500" />
                <span>20-50%</span>
              </div>
              <div className="flex items-center gap-1">
                <div className="h-3 w-3 rounded-sm bg-orange-500" />
                <span>50-80%</span>
              </div>
              <div className="flex items-center gap-1">
                <div className="h-3 w-3 rounded-sm bg-red-500" />
                <span>80-100%</span>
              </div>
            </div>

            {/* Tooltip (rendered via portal-like fixed positioning) */}
            {tooltip && (
              <div
                className="fixed z-50 pointer-events-none rounded-md border bg-popover px-3 py-2 text-xs text-popover-foreground shadow-md"
                style={{
                  left: tooltip.x,
                  top: tooltip.y - 8,
                  transform: "translate(-50%, -100%)",
                }}
              >
                <div className="space-y-1">
                  <div className="font-semibold">
                    {utilizationBandLabel(tooltip.cell.avg_utilization)}
                  </div>
                  <div>
                    Utilization:{" "}
                    <span className="font-mono">
                      {tooltip.cell.avg_utilization.toFixed(1)}%
                    </span>
                  </div>
                  <div>
                    Memory:{" "}
                    <span className="font-mono">
                      {tooltip.cell.avg_memory.toFixed(1)}%
                    </span>
                  </div>
                  <div>
                    Time:{" "}
                    <span className="font-mono">{tooltip.cell.label}</span>
                  </div>
                  <div className="text-muted-foreground truncate max-w-[220px]">
                    GPU: {tooltip.cell.gpu_uuid}
                  </div>
                </div>
              </div>
            )}
          </div>
        )}
      </CardContent>
    </Card>
  );
}
