# Dashboard Features Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add drill-down pages, GPU heatmap, CSV export, and budget alerts to the InferCost dashboard.

**Architecture:** Extend the existing Next.js App Router dashboard with new routes, Recharts visualizations, and client-side export. All data comes from the existing Go backend REST API (with mock data fallback).

**Tech Stack:** Next.js 16, React 19, Recharts 3, Tailwind CSS v4, shadcn/ui, TypeScript 5

---

### Task 1: Namespace Drill-Down Page

**Files:**
- Create: `dashboard/app/dashboard/namespaces/[namespace]/page.tsx`
- Modify: `dashboard/components/charts/namespace-costs.tsx` (add click handler)
- Create: `dashboard/components/charts/workload-costs.tsx`

**Description:**
Add a drill-down page so clicking a namespace bar in the BarChart navigates to `/dashboard/namespaces/{namespace}` showing that namespace's workloads.

**Requirements:**
1. Make each bar in `NamespaceCostsChart` clickable — clicking navigates to `/dashboard/namespaces/{namespace}`
2. Create the `/dashboard/namespaces/[namespace]/page.tsx` route:
   - Use `useParams()` to get namespace from URL
   - Call `getWorkloadCosts("default", namespace)` from `lib/api.ts` (already defined, unused)
   - Display a breadcrumb: Dashboard > {namespace}
   - Show a summary card: total GPU hours, avg utilization, pod count for this namespace
   - Render a `WorkloadCostsChart` (horizontal BarChart) showing each pod's GPU hours
   - Show a table below the chart listing pod_name, gpu_hours, avg_utilization
3. Create `WorkloadCostsChart` component:
   - Horizontal BarChart (Recharts) with pod_name on Y-axis, gpu_hours on X-axis
   - Same styling as existing NamespaceCostsChart (use chart-1 color, CartesianGrid, Tooltip)
   - Props: `data: WorkloadCost[]`, `loading: boolean`
4. Back button to return to `/dashboard`

**Step 1:** Create `workload-costs.tsx` chart component
**Step 2:** Create the namespace drill-down page at `app/dashboard/namespaces/[namespace]/page.tsx`
**Step 3:** Modify `namespace-costs.tsx` to add click navigation using `useRouter`
**Step 4:** Verify the page renders with mock API data
**Step 5:** Commit

---

### Task 2: GPU Heatmap Visualization

**Files:**
- Create: `dashboard/components/charts/gpu-heatmap.tsx`
- Modify: `dashboard/app/dashboard/page.tsx` (add heatmap section)
- Modify: `dashboard/lib/api.ts` (no changes needed — uses existing getGPUUtilization)

**Description:**
Add a GPU utilization heatmap to the main dashboard page. This shows a time-series grid where each row is a GPU and each column is a time bucket, with cell color indicating utilization level.

**Requirements:**
1. Create `GPUHeatmap` component:
   - Props: `data: GPUUtilPoint[]`, `loading: boolean`
   - Group data by `gpu_uuid` (rows) and time buckets (columns)
   - Render a CSS grid where each cell is colored by utilization:
     - 0-20%: green (low/idle)
     - 20-50%: yellow (moderate)
     - 50-80%: orange (good)
     - 80-100%: red (saturated)
   - Show gpu_uuid (truncated) as row label
   - Show time (HH:mm) as column header
   - Tooltip on hover showing exact utilization %, memory %, timestamp, GPU UUID
   - Use Tailwind classes for colors, no external heatmap library
2. Add heatmap to dashboard page:
   - Place it in a new Card below the existing 2-column chart grid
   - Card title: "GPU Utilization Heatmap"
   - Full width across both columns
3. Loading skeleton when data is loading

**Step 1:** Create `gpu-heatmap.tsx` component with CSS grid layout
**Step 2:** Add the heatmap Card section to `dashboard/page.tsx`
**Step 3:** Verify rendering with mock data (mock returns 24 hourly points for 1 GPU)
**Step 4:** Commit

---

### Task 3: CSV Export

**Files:**
- Create: `dashboard/lib/csv-export.ts`
- Modify: `dashboard/app/dashboard/page.tsx` (add export button)
- Modify: `dashboard/app/dashboard/namespaces/[namespace]/page.tsx` (add export button)

**Description:**
Add CSV export functionality to both the main dashboard and the namespace drill-down page.

**Requirements:**
1. Create `csv-export.ts` utility:
   - `exportToCSV(data: Record<string, unknown>[], filename: string): void`
   - Convert array of objects to CSV string (headers from first object keys)
   - Handle commas and quotes in values (RFC 4180)
   - Trigger browser download with the given filename
   - No external library — pure JavaScript implementation
2. Add "Export CSV" button to main dashboard page:
   - Position: top-right of the page, next to the heading
   - Exports namespace costs data (namespace, gpu_hours, avg_utilization, pod_count)
   - Filename: `infercost-namespaces-{date}.csv`
   - Use the existing Button component (variant: outline, size: sm)
   - Add a download icon from Lucide (already installed)
3. Add "Export CSV" button to namespace drill-down page:
   - Exports workload costs for that namespace (pod_name, gpu_hours, avg_utilization)
   - Filename: `infercost-{namespace}-workloads-{date}.csv`
4. Buttons disabled while data is loading

**Step 1:** Create `csv-export.ts` utility function
**Step 2:** Add export button to main dashboard page
**Step 3:** Add export button to namespace drill-down page
**Step 4:** Verify CSV downloads correctly with mock data
**Step 5:** Commit

---

### Task 4: Budget Alerts Display

**Files:**
- Create: `dashboard/components/budget-alerts.tsx`
- Modify: `dashboard/app/dashboard/page.tsx` (add alerts section)
- Modify: `dashboard/types/index.ts` (add BudgetAlert type)

**Description:**
Add a budget alerts section to the dashboard. Since the backend doesn't have an alerts endpoint yet, use hardcoded demo alerts that show what the feature will look like.

**Requirements:**
1. Add `BudgetAlert` type to `types/index.ts`:
   ```typescript
   interface BudgetAlert {
     id: string
     severity: "warning" | "critical"
     message: string
     namespace: string
     current_spend: number
     threshold: number
     triggered_at: string
   }
   ```
2. Create `BudgetAlerts` component:
   - Props: `alerts: BudgetAlert[]`
   - Render each alert as a row in a card:
     - Warning alerts: amber/yellow left border
     - Critical alerts: red left border
     - Show: severity badge, message, namespace, current spend vs threshold, time ago
   - If no alerts: show a green "All clear" message
   - Max 5 alerts shown, sorted by severity (critical first) then time
3. Add alerts section to dashboard page:
   - Place below the GPU heatmap
   - Card title: "Budget Alerts"
   - Use 3 hardcoded demo alerts:
     - Critical: "ml-training" namespace exceeded $5,000/week budget (currently $6,230)
     - Warning: "inference" namespace at 85% of $3,000/week budget (currently $2,550)
     - Warning: Daily spend 2.3x rolling average for "dev-experiments"
   - Full width card
4. Style using the existing Pasona color tokens where applicable

**Step 1:** Add BudgetAlert type
**Step 2:** Create `budget-alerts.tsx` component
**Step 3:** Add alerts section with demo data to dashboard page
**Step 4:** Verify rendering
**Step 5:** Commit
