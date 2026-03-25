"use client";

import { useMemo } from "react";
import { AlertTriangle, CheckCircle, ShieldAlert } from "lucide-react";
import { cn } from "@/lib/utils";
import type { BudgetAlert } from "@/types";

interface BudgetAlertsProps {
  alerts: BudgetAlert[];
}

const MAX_ALERTS = 5;

const SEVERITY_WEIGHT: Record<BudgetAlert["severity"], number> = {
  critical: 0,
  warning: 1,
};

/** Return a human-readable relative time string (e.g. "2 hours ago"). */
function timeAgo(iso: string): string {
  const now = Date.now();
  const then = new Date(iso).getTime();
  const diffMs = now - then;

  const seconds = Math.floor(diffMs / 1000);
  if (seconds < 60) return "just now";

  const minutes = Math.floor(seconds / 60);
  if (minutes < 60) return `${minutes}m ago`;

  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;

  const days = Math.floor(hours / 24);
  return `${days}d ago`;
}

function formatCurrency(amount: number): string {
  return `$${amount.toLocaleString()}`;
}

export function BudgetAlerts({ alerts }: BudgetAlertsProps) {
  const sorted = useMemo(() => {
    return [...alerts]
      .sort((a, b) => {
        const weightDiff = SEVERITY_WEIGHT[a.severity] - SEVERITY_WEIGHT[b.severity];
        if (weightDiff !== 0) return weightDiff;
        return (
          new Date(b.triggered_at).getTime() -
          new Date(a.triggered_at).getTime()
        );
      })
      .slice(0, MAX_ALERTS);
  }, [alerts]);

  if (sorted.length === 0) {
    return (
      <div role="status" className="flex items-center gap-2 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800 dark:border-green-800 dark:bg-green-950/30 dark:text-green-300">
        <CheckCircle className="size-4 shrink-0" />
        <span>All clear — no budget alerts at this time.</span>
      </div>
    );
  }

  return (
    <div className="space-y-2" aria-label="Budget alerts">
      {sorted.map((alert) => {
        const isCritical = alert.severity === "critical";

        return (
          <div
            key={alert.id}
            role={isCritical ? "alert" : "status"}
            className={cn(
              "flex flex-col gap-1 rounded-md border border-l-4 px-4 py-3 sm:flex-row sm:items-center sm:gap-4",
              isCritical
                ? "border-l-red-500 border-red-200 bg-red-50 dark:border-red-800 dark:border-l-red-500 dark:bg-red-950/30"
                : "border-l-amber-500 border-amber-200 bg-amber-50 dark:border-amber-800 dark:border-l-amber-500 dark:bg-amber-950/30"
            )}
          >
            {/* Severity badge */}
            <span
              className={cn(
                "inline-flex w-fit items-center gap-1 rounded-full px-2 py-0.5 text-xs font-semibold",
                isCritical
                  ? "bg-red-100 text-red-800 dark:bg-red-900/50 dark:text-red-300"
                  : "bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-300"
              )}
            >
              {isCritical ? (
                <ShieldAlert className="size-3" />
              ) : (
                <AlertTriangle className="size-3" />
              )}
              {isCritical ? "Critical" : "Warning"}
            </span>

            {/* Message and namespace */}
            <div className="flex-1 min-w-0">
              <p
                className={cn(
                  "text-sm font-medium",
                  isCritical
                    ? "text-red-900 dark:text-red-200"
                    : "text-amber-900 dark:text-amber-200"
                )}
              >
                {alert.message}
              </p>
              <p className="text-xs text-muted-foreground">
                Namespace:{" "}
                <span className="font-mono font-medium">
                  {alert.namespace}
                </span>
              </p>
            </div>

            {/* Spend vs threshold */}
            <div className="text-xs text-muted-foreground whitespace-nowrap">
              <span className="font-mono font-semibold">
                {formatCurrency(alert.current_spend)}
              </span>{" "}
              / {formatCurrency(alert.threshold)}
            </div>

            {/* Time ago */}
            <div className="text-xs text-muted-foreground whitespace-nowrap">
              {timeAgo(alert.triggered_at)}
            </div>
          </div>
        );
      })}
    </div>
  );
}
