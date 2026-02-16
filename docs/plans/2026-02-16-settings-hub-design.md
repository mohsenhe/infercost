# Settings Hub Design

## Goal

Add a full settings page to the InferCost dashboard at `/dashboard/settings` with 4 sections: Clusters, Budget Alerts, User Profile, and Preferences. Settings are persisted via new Go REST API endpoints backed by SQLite.

## Architecture

**Backend:** New settings endpoints in the existing Go backend. SQLite for CRUD settings storage alongside ClickHouse for time-series metrics. This avoids adding new services while using the right tool for the job — ClickHouse handles analytics, SQLite handles config.

**Frontend:** New Next.js page with tab-based layout. Each tab contains forms/tables for managing its section. Inline editing, modals for complex forms, toast notifications for feedback.

**Data flow:**

```
Dashboard Settings UI  ←→  Go Backend (Gin)  ←→  SQLite (settings.db)
```

## Settings Sections

### 1. Clusters

Manage cluster connections that appear in the dashboard.

| Field | Type | Description |
|-------|------|-------------|
| id | string (UUID) | Auto-generated |
| name | string | Display name (e.g. "production-us-east") |
| endpoint | string | Agent/API endpoint URL |
| token | string | Authentication token for agent |
| is_active | boolean | Whether to show in dashboard |
| created_at | timestamp | Auto-set |
| updated_at | timestamp | Auto-updated |

### 2. Budget Alert Thresholds

User-defined spending limits per namespace. Replaces hardcoded demo alerts.

| Field | Type | Description |
|-------|------|-------------|
| id | string (UUID) | Auto-generated |
| cluster_id | string | Which cluster this applies to |
| namespace | string | Target namespace |
| threshold | float64 | Spending limit in USD |
| period | string | "daily" or "weekly" |
| severity | string | "warning" or "critical" |
| enabled | boolean | Active or paused |
| created_at | timestamp | Auto-set |
| updated_at | timestamp | Auto-updated |

### 3. User Profile

Display-only section showing info from Google OAuth session.

- Display name
- Email
- Avatar
- Last sign-in time

No backend storage needed — reads from NextAuth session.

### 4. Preferences

UI defaults that affect dashboard behavior.

| Field | Type | Description |
|-------|------|-------------|
| user_id | string | From OAuth (email or sub) |
| default_cluster | string | Cluster ID to show by default |
| time_range | string | "7d", "14d", or "30d" |
| theme | string | "light", "dark", or "system" |
| updated_at | timestamp | Auto-updated |

## API Endpoints

### Clusters

```
GET    /api/v1/settings/clusters          → ClusterConfig[]
POST   /api/v1/settings/clusters          → ClusterConfig
PUT    /api/v1/settings/clusters/{id}     → ClusterConfig
DELETE /api/v1/settings/clusters/{id}     → 204
```

### Alert Thresholds

```
GET    /api/v1/settings/alerts            → AlertThreshold[]
POST   /api/v1/settings/alerts            → AlertThreshold
PUT    /api/v1/settings/alerts/{id}       → AlertThreshold
DELETE /api/v1/settings/alerts/{id}       → 204
```

### Preferences

```
GET    /api/v1/settings/preferences       → UserPreferences
PUT    /api/v1/settings/preferences       → UserPreferences
```

All endpoints return JSON. Standard error responses: 400 (validation), 404 (not found), 500 (server error).

## Frontend Design

### Layout

- New sidebar nav item: "Settings" with gear icon
- Route: `/dashboard/settings`
- Tab bar at the top: Clusters | Alerts | Profile | Preferences
- URL-synced tabs via query param: `/dashboard/settings?tab=clusters`

### Clusters Tab

- Table listing all clusters (name, endpoint, status badge, actions)
- "Add Cluster" button opens a modal form
- Inline toggle for active/inactive
- Edit/Delete actions per row

### Alerts Tab

- Table listing alert thresholds (namespace, threshold, period, severity, enabled)
- "Add Alert" button opens a modal form
- Inline toggle for enabled/disabled
- Edit/Delete actions per row

### Profile Tab

- Read-only card showing Google OAuth info
- Avatar, name, email, last sign-in
- Sign out button

### Preferences Tab

- Simple form with:
  - Default cluster dropdown
  - Time range radio group (7d / 14d / 30d)
  - Theme selector (light / dark / system)
- Save button with success toast

## SQLite Schema

```sql
CREATE TABLE IF NOT EXISTS cluster_configs (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    endpoint TEXT NOT NULL,
    token TEXT NOT NULL DEFAULT '',
    is_active INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE IF NOT EXISTS alert_thresholds (
    id TEXT PRIMARY KEY,
    cluster_id TEXT NOT NULL,
    namespace TEXT NOT NULL,
    threshold REAL NOT NULL,
    period TEXT NOT NULL DEFAULT 'weekly',
    severity TEXT NOT NULL DEFAULT 'warning',
    enabled INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL DEFAULT (datetime('now')),
    updated_at TEXT NOT NULL DEFAULT (datetime('now')),
    FOREIGN KEY (cluster_id) REFERENCES cluster_configs(id)
);

CREATE TABLE IF NOT EXISTS user_preferences (
    user_id TEXT PRIMARY KEY,
    default_cluster TEXT,
    time_range TEXT NOT NULL DEFAULT '7d',
    theme TEXT NOT NULL DEFAULT 'system',
    updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

## Technology Choices

- **SQLite driver:** `modernc.org/sqlite` (pure Go, no CGO required)
- **UUID generation:** `google/uuid`
- **Frontend tabs:** shadcn/ui Tabs component
- **Forms:** Controlled React forms with shadcn/ui Input, Select, Switch
- **Toasts:** shadcn/ui Sonner (already in project)
- **Modals:** shadcn/ui Dialog
