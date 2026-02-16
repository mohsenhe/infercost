# Settings Hub Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a full settings page to InferCost with backend persistence, covering cluster management, budget alert thresholds, user profile, and UI preferences.

**Architecture:** New `SettingsStore` interface backed by SQLite in the Go backend, with CRUD REST endpoints under `/api/v1/settings/`. New Next.js settings page at `/dashboard/settings` with tab-based UI using shadcn/ui Tabs, Dialog, Select, Switch, and Sonner components.

**Tech Stack:** Go 1.24, Gin, SQLite (modernc.org/sqlite), google/uuid, Next.js 16, React 19, shadcn/ui, Tailwind CSS v4, TypeScript 5

---

### Task 1: SQLite Store Foundation

**Files:**
- Create: `backend/internal/store/sqlite.go`
- Create: `backend/internal/store/sqlite_test.go`
- Modify: `backend/internal/config/config.go`
- Modify: `backend/go.mod` (via `go get`)

**Description:**
Create the SQLite store with schema auto-migration. Define the `SettingsStore` interface and the concrete `SQLiteStore` implementation. Add `SQLiteDBPath` config field.

**Step 1:** Add SQLite dependency

Run:
```bash
cd backend && go get modernc.org/sqlite && go get github.com/google/uuid
```

**Step 2:** Add SQLite path to config

Modify `backend/internal/config/config.go`:
- Add `SQLiteDBPath string` field to `ServerConfig`
- Add `SQLiteDBPath: envOrDefault("KUBECOSTAI_SQLITE_PATH", "settings.db")` to `Load()`

**Step 3:** Create `backend/internal/store/sqlite.go`

```go
package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

// ---- Models ----

type ClusterConfig struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Endpoint  string `json:"endpoint"`
	Token     string `json:"token"`
	IsActive  bool   `json:"is_active"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AlertThreshold struct {
	ID        string  `json:"id"`
	ClusterID string  `json:"cluster_id"`
	Namespace string  `json:"namespace"`
	Threshold float64 `json:"threshold"`
	Period    string  `json:"period"`
	Severity  string  `json:"severity"`
	Enabled   bool    `json:"enabled"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

type UserPreferences struct {
	UserID         string `json:"user_id"`
	DefaultCluster string `json:"default_cluster"`
	TimeRange      string `json:"time_range"`
	Theme          string `json:"theme"`
	UpdatedAt      string `json:"updated_at"`
}

// ---- Interface ----

type SettingsStore interface {
	// Clusters
	ListClusters() ([]ClusterConfig, error)
	GetCluster(id string) (*ClusterConfig, error)
	CreateCluster(name, endpoint, token string) (*ClusterConfig, error)
	UpdateCluster(id, name, endpoint, token string, isActive bool) (*ClusterConfig, error)
	DeleteCluster(id string) error

	// Alert Thresholds
	ListAlertThresholds() ([]AlertThreshold, error)
	CreateAlertThreshold(clusterID, namespace string, threshold float64, period, severity string) (*AlertThreshold, error)
	UpdateAlertThreshold(id, clusterID, namespace string, threshold float64, period, severity string, enabled bool) (*AlertThreshold, error)
	DeleteAlertThreshold(id string) error

	// User Preferences
	GetPreferences(userID string) (*UserPreferences, error)
	UpsertPreferences(userID, defaultCluster, timeRange, theme string) (*UserPreferences, error)
}

// ---- Implementation ----

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Enable WAL mode for better concurrent read performance
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("set WAL mode: %w", err)
	}
	s := &SQLiteStore{db: db}
	if err := s.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS cluster_configs (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		endpoint TEXT NOT NULL,
		token TEXT NOT NULL DEFAULT '',
		is_active INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS alert_thresholds (
		id TEXT PRIMARY KEY,
		cluster_id TEXT NOT NULL,
		namespace TEXT NOT NULL,
		threshold REAL NOT NULL,
		period TEXT NOT NULL DEFAULT 'weekly',
		severity TEXT NOT NULL DEFAULT 'warning',
		enabled INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (cluster_id) REFERENCES cluster_configs(id) ON DELETE CASCADE
	);
	CREATE TABLE IF NOT EXISTS user_preferences (
		user_id TEXT PRIMARY KEY,
		default_cluster TEXT NOT NULL DEFAULT '',
		time_range TEXT NOT NULL DEFAULT '7d',
		theme TEXT NOT NULL DEFAULT 'system',
		updated_at TEXT NOT NULL
	);
	`
	_, err := s.db.Exec(schema)
	return err
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// ---- Clusters ----

func (s *SQLiteStore) ListClusters() ([]ClusterConfig, error) {
	rows, err := s.db.Query("SELECT id, name, endpoint, token, is_active, created_at, updated_at FROM cluster_configs ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clusters []ClusterConfig
	for rows.Next() {
		var c ClusterConfig
		var active int
		if err := rows.Scan(&c.ID, &c.Name, &c.Endpoint, &c.Token, &active, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.IsActive = active == 1
		clusters = append(clusters, c)
	}
	return clusters, rows.Err()
}

func (s *SQLiteStore) GetCluster(id string) (*ClusterConfig, error) {
	var c ClusterConfig
	var active int
	err := s.db.QueryRow(
		"SELECT id, name, endpoint, token, is_active, created_at, updated_at FROM cluster_configs WHERE id = ?", id,
	).Scan(&c.ID, &c.Name, &c.Endpoint, &c.Token, &active, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.IsActive = active == 1
	return &c, nil
}

func (s *SQLiteStore) CreateCluster(name, endpoint, token string) (*ClusterConfig, error) {
	c := ClusterConfig{
		ID:        uuid.New().String(),
		Name:      name,
		Endpoint:  endpoint,
		Token:     token,
		IsActive:  true,
		CreatedAt: now(),
		UpdatedAt: now(),
	}
	_, err := s.db.Exec(
		"INSERT INTO cluster_configs (id, name, endpoint, token, is_active, created_at, updated_at) VALUES (?, ?, ?, ?, 1, ?, ?)",
		c.ID, c.Name, c.Endpoint, c.Token, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *SQLiteStore) UpdateCluster(id, name, endpoint, token string, isActive bool) (*ClusterConfig, error) {
	active := 0
	if isActive {
		active = 1
	}
	ts := now()
	res, err := s.db.Exec(
		"UPDATE cluster_configs SET name = ?, endpoint = ?, token = ?, is_active = ?, updated_at = ? WHERE id = ?",
		name, endpoint, token, active, ts, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, nil
	}
	return s.GetCluster(id)
}

func (s *SQLiteStore) DeleteCluster(id string) error {
	_, err := s.db.Exec("DELETE FROM cluster_configs WHERE id = ?", id)
	return err
}

// ---- Alert Thresholds ----

func (s *SQLiteStore) ListAlertThresholds() ([]AlertThreshold, error) {
	rows, err := s.db.Query("SELECT id, cluster_id, namespace, threshold, period, severity, enabled, created_at, updated_at FROM alert_thresholds ORDER BY created_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []AlertThreshold
	for rows.Next() {
		var a AlertThreshold
		var enabled int
		if err := rows.Scan(&a.ID, &a.ClusterID, &a.Namespace, &a.Threshold, &a.Period, &a.Severity, &enabled, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		a.Enabled = enabled == 1
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (s *SQLiteStore) CreateAlertThreshold(clusterID, namespace string, threshold float64, period, severity string) (*AlertThreshold, error) {
	a := AlertThreshold{
		ID:        uuid.New().String(),
		ClusterID: clusterID,
		Namespace: namespace,
		Threshold: threshold,
		Period:    period,
		Severity:  severity,
		Enabled:   true,
		CreatedAt: now(),
		UpdatedAt: now(),
	}
	_, err := s.db.Exec(
		"INSERT INTO alert_thresholds (id, cluster_id, namespace, threshold, period, severity, enabled, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?)",
		a.ID, a.ClusterID, a.Namespace, a.Threshold, a.Period, a.Severity, a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *SQLiteStore) UpdateAlertThreshold(id, clusterID, namespace string, threshold float64, period, severity string, enabled bool) (*AlertThreshold, error) {
	en := 0
	if enabled {
		en = 1
	}
	ts := now()
	res, err := s.db.Exec(
		"UPDATE alert_thresholds SET cluster_id = ?, namespace = ?, threshold = ?, period = ?, severity = ?, enabled = ?, updated_at = ? WHERE id = ?",
		clusterID, namespace, threshold, period, severity, en, ts, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, nil
	}
	var a AlertThreshold
	var enOut int
	err = s.db.QueryRow(
		"SELECT id, cluster_id, namespace, threshold, period, severity, enabled, created_at, updated_at FROM alert_thresholds WHERE id = ?", id,
	).Scan(&a.ID, &a.ClusterID, &a.Namespace, &a.Threshold, &a.Period, &a.Severity, &enOut, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	a.Enabled = enOut == 1
	return &a, nil
}

func (s *SQLiteStore) DeleteAlertThreshold(id string) error {
	_, err := s.db.Exec("DELETE FROM alert_thresholds WHERE id = ?", id)
	return err
}

// ---- User Preferences ----

func (s *SQLiteStore) GetPreferences(userID string) (*UserPreferences, error) {
	var p UserPreferences
	err := s.db.QueryRow(
		"SELECT user_id, default_cluster, time_range, theme, updated_at FROM user_preferences WHERE user_id = ?", userID,
	).Scan(&p.UserID, &p.DefaultCluster, &p.TimeRange, &p.Theme, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		// Return defaults
		return &UserPreferences{
			UserID:         userID,
			DefaultCluster: "",
			TimeRange:      "7d",
			Theme:          "system",
			UpdatedAt:      now(),
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *SQLiteStore) UpsertPreferences(userID, defaultCluster, timeRange, theme string) (*UserPreferences, error) {
	ts := now()
	_, err := s.db.Exec(
		`INSERT INTO user_preferences (user_id, default_cluster, time_range, theme, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   default_cluster = excluded.default_cluster,
		   time_range = excluded.time_range,
		   theme = excluded.theme,
		   updated_at = excluded.updated_at`,
		userID, defaultCluster, timeRange, theme, ts,
	)
	if err != nil {
		return nil, err
	}
	return s.GetPreferences(userID)
}
```

**Step 4:** Create `backend/internal/store/sqlite_test.go`

```go
package store

import (
	"os"
	"testing"
)

func newTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	path := t.TempDir() + "/test.db"
	s, err := NewSQLiteStore(path)
	if err != nil {
		t.Fatalf("NewSQLiteStore: %v", err)
	}
	t.Cleanup(func() {
		s.Close()
		os.Remove(path)
	})
	return s
}

func TestClusterCRUD(t *testing.T) {
	s := newTestStore(t)

	// Create
	c, err := s.CreateCluster("prod", "https://prod.example.com", "tok-123")
	if err != nil {
		t.Fatalf("CreateCluster: %v", err)
	}
	if c.Name != "prod" || c.Endpoint != "https://prod.example.com" || !c.IsActive {
		t.Errorf("unexpected cluster: %+v", c)
	}

	// List
	clusters, err := s.ListClusters()
	if err != nil {
		t.Fatalf("ListClusters: %v", err)
	}
	if len(clusters) != 1 {
		t.Fatalf("expected 1 cluster, got %d", len(clusters))
	}

	// Update
	updated, err := s.UpdateCluster(c.ID, "production", "https://prod.example.com", "tok-456", false)
	if err != nil {
		t.Fatalf("UpdateCluster: %v", err)
	}
	if updated.Name != "production" || updated.IsActive {
		t.Errorf("unexpected update: %+v", updated)
	}

	// Get
	got, err := s.GetCluster(c.ID)
	if err != nil {
		t.Fatalf("GetCluster: %v", err)
	}
	if got.Name != "production" {
		t.Errorf("expected 'production', got %q", got.Name)
	}

	// Delete
	if err := s.DeleteCluster(c.ID); err != nil {
		t.Fatalf("DeleteCluster: %v", err)
	}
	got, err = s.GetCluster(c.ID)
	if err != nil {
		t.Fatalf("GetCluster after delete: %v", err)
	}
	if got != nil {
		t.Error("expected nil after delete")
	}
}

func TestAlertThresholdCRUD(t *testing.T) {
	s := newTestStore(t)

	// Need a cluster first (FK constraint)
	c, _ := s.CreateCluster("test-cluster", "https://test.com", "")

	// Create
	a, err := s.CreateAlertThreshold(c.ID, "ml-training", 5000, "weekly", "critical")
	if err != nil {
		t.Fatalf("CreateAlertThreshold: %v", err)
	}
	if a.Namespace != "ml-training" || a.Threshold != 5000 || !a.Enabled {
		t.Errorf("unexpected alert: %+v", a)
	}

	// List
	alerts, err := s.ListAlertThresholds()
	if err != nil {
		t.Fatalf("ListAlertThresholds: %v", err)
	}
	if len(alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(alerts))
	}

	// Update
	updated, err := s.UpdateAlertThreshold(a.ID, c.ID, "ml-training", 6000, "daily", "warning", false)
	if err != nil {
		t.Fatalf("UpdateAlertThreshold: %v", err)
	}
	if updated.Threshold != 6000 || updated.Period != "daily" || updated.Enabled {
		t.Errorf("unexpected update: %+v", updated)
	}

	// Delete
	if err := s.DeleteAlertThreshold(a.ID); err != nil {
		t.Fatalf("DeleteAlertThreshold: %v", err)
	}
	alerts, _ = s.ListAlertThresholds()
	if len(alerts) != 0 {
		t.Error("expected 0 alerts after delete")
	}
}

func TestPreferencesUpsert(t *testing.T) {
	s := newTestStore(t)

	// Get defaults (no row yet)
	p, err := s.GetPreferences("user@example.com")
	if err != nil {
		t.Fatalf("GetPreferences: %v", err)
	}
	if p.TimeRange != "7d" || p.Theme != "system" {
		t.Errorf("unexpected defaults: %+v", p)
	}

	// Upsert (insert)
	p, err = s.UpsertPreferences("user@example.com", "cluster-1", "14d", "dark")
	if err != nil {
		t.Fatalf("UpsertPreferences: %v", err)
	}
	if p.TimeRange != "14d" || p.Theme != "dark" || p.DefaultCluster != "cluster-1" {
		t.Errorf("unexpected prefs: %+v", p)
	}

	// Upsert (update)
	p, err = s.UpsertPreferences("user@example.com", "cluster-2", "30d", "light")
	if err != nil {
		t.Fatalf("UpsertPreferences update: %v", err)
	}
	if p.TimeRange != "30d" || p.DefaultCluster != "cluster-2" {
		t.Errorf("unexpected update: %+v", p)
	}
}

func TestUpdateNonexistentCluster(t *testing.T) {
	s := newTestStore(t)

	got, err := s.UpdateCluster("nonexistent", "name", "endpoint", "token", true)
	if err != nil {
		t.Fatalf("UpdateCluster: %v", err)
	}
	if got != nil {
		t.Error("expected nil for nonexistent cluster")
	}
}
```

**Step 5:** Run tests

Run:
```bash
cd backend && go test ./internal/store/ -v -count=1
```
Expected: All tests PASS

**Step 6:** Commit

```bash
git add backend/internal/store/sqlite.go backend/internal/store/sqlite_test.go backend/internal/config/config.go backend/go.mod backend/go.sum
git commit -m "feat(backend): add SQLite settings store with CRUD operations"
```

---

### Task 2: Settings HTTP Handlers

**Files:**
- Create: `backend/internal/gateway/settings_handlers.go`
- Modify: `backend/internal/gateway/http_server.go`
- Modify: `backend/cmd/server/main.go`

**Description:**
Create Gin handlers for all settings CRUD endpoints. Register them in the HTTP server. Wire SQLite store initialization into `main.go`.

**Step 1:** Create `backend/internal/gateway/settings_handlers.go`

```go
package gateway

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/kubecostai/backend/internal/store"
)

// RegisterSettingsRoutes adds all settings CRUD routes to the given router group.
func RegisterSettingsRoutes(group *gin.RouterGroup, settings store.SettingsStore) {
	if settings == nil {
		return
	}

	s := group.Group("/settings")
	{
		// Clusters
		s.GET("/clusters", listClustersHandler(settings))
		s.POST("/clusters", createClusterHandler(settings))
		s.PUT("/clusters/:id", updateClusterHandler(settings))
		s.DELETE("/clusters/:id", deleteClusterHandler(settings))

		// Alert Thresholds
		s.GET("/alerts", listAlertsHandler(settings))
		s.POST("/alerts", createAlertHandler(settings))
		s.PUT("/alerts/:id", updateAlertHandler(settings))
		s.DELETE("/alerts/:id", deleteAlertHandler(settings))

		// Preferences
		s.GET("/preferences", getPreferencesHandler(settings))
		s.PUT("/preferences", updatePreferencesHandler(settings))
	}
}

// ---- Cluster Handlers ----

func listClustersHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		clusters, err := s.ListClusters()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if clusters == nil {
			clusters = []store.ClusterConfig{}
		}
		c.JSON(http.StatusOK, clusters)
	}
}

type createClusterRequest struct {
	Name     string `json:"name" binding:"required"`
	Endpoint string `json:"endpoint" binding:"required"`
	Token    string `json:"token"`
}

func createClusterHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createClusterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		cluster, err := s.CreateCluster(req.Name, req.Endpoint, req.Token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, cluster)
	}
}

type updateClusterRequest struct {
	Name     string `json:"name" binding:"required"`
	Endpoint string `json:"endpoint" binding:"required"`
	Token    string `json:"token"`
	IsActive bool   `json:"is_active"`
}

func updateClusterHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req updateClusterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		cluster, err := s.UpdateCluster(id, req.Name, req.Endpoint, req.Token, req.IsActive)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if cluster == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "cluster not found"})
			return
		}
		c.JSON(http.StatusOK, cluster)
	}
}

func deleteClusterHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := s.DeleteCluster(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ---- Alert Threshold Handlers ----

func listAlertsHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		alerts, err := s.ListAlertThresholds()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if alerts == nil {
			alerts = []store.AlertThreshold{}
		}
		c.JSON(http.StatusOK, alerts)
	}
}

type createAlertRequest struct {
	ClusterID string  `json:"cluster_id" binding:"required"`
	Namespace string  `json:"namespace" binding:"required"`
	Threshold float64 `json:"threshold" binding:"required"`
	Period    string  `json:"period" binding:"required"`
	Severity  string  `json:"severity" binding:"required"`
}

func createAlertHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req createAlertRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		alert, err := s.CreateAlertThreshold(req.ClusterID, req.Namespace, req.Threshold, req.Period, req.Severity)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, alert)
	}
}

type updateAlertRequest struct {
	ClusterID string  `json:"cluster_id" binding:"required"`
	Namespace string  `json:"namespace" binding:"required"`
	Threshold float64 `json:"threshold" binding:"required"`
	Period    string  `json:"period" binding:"required"`
	Severity  string  `json:"severity" binding:"required"`
	Enabled   bool    `json:"enabled"`
}

func updateAlertHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var req updateAlertRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		alert, err := s.UpdateAlertThreshold(id, req.ClusterID, req.Namespace, req.Threshold, req.Period, req.Severity, req.Enabled)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if alert == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "alert threshold not found"})
			return
		}
		c.JSON(http.StatusOK, alert)
	}
}

func deleteAlertHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := s.DeleteAlertThreshold(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

// ---- Preferences Handlers ----

func getPreferencesHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.Query("user_id")
		if userID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user_id query parameter required"})
			return
		}
		prefs, err := s.GetPreferences(userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, prefs)
	}
}

type updatePreferencesRequest struct {
	UserID         string `json:"user_id" binding:"required"`
	DefaultCluster string `json:"default_cluster"`
	TimeRange      string `json:"time_range" binding:"required"`
	Theme          string `json:"theme" binding:"required"`
}

func updatePreferencesHandler(s store.SettingsStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req updatePreferencesRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		prefs, err := s.UpsertPreferences(req.UserID, req.DefaultCluster, req.TimeRange, req.Theme)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, prefs)
	}
}
```

**Step 2:** Modify `backend/internal/gateway/http_server.go`

Change `NewHTTPServer` signature to accept the settings store, and register settings routes:

```go
func NewHTTPServer(queryStore QueryStore, settingsStore store.SettingsStore) *gin.Engine {
	// ... existing setup ...

	api := r.Group("/api/v1")
	{
		// existing routes...
		api.GET("/clusters/:clusterId/overview", clusterOverviewHandler(queryStore))
		api.GET("/clusters/:clusterId/namespaces", namespaceCostsHandler(queryStore))
		api.GET("/clusters/:clusterId/namespaces/:namespace/workloads", workloadCostsHandler(queryStore))
		api.GET("/clusters/:clusterId/gpu-utilization", gpuUtilizationHandler(queryStore))

		// Settings routes
		RegisterSettingsRoutes(api, settingsStore)
	}

	return r
}
```

Add import for `store` package:
```go
import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/kubecostai/backend/internal/store"
)
```

**Step 3:** Modify `backend/cmd/server/main.go`

Add SQLite store initialization and pass it to the HTTP server:

```go
func main() {
	cfg := config.Load()
	log.Printf("kubecostai-server starting (gRPC=%s, HTTP=%s)", cfg.GRPCAddr, cfg.HTTPAddr)

	// Initialize SQLite settings store
	settingsStore, err := store.NewSQLiteStore(cfg.SQLiteDBPath)
	if err != nil {
		log.Printf("WARNING: SQLite unavailable (%v), settings endpoints disabled", err)
	} else {
		log.Printf("SQLite settings store initialized at %s", cfg.SQLiteDBPath)
		defer settingsStore.Close()
	}

	// Try to connect to ClickHouse
	chStore, err := store.NewClickHouseStore(cfg.ClickHouseDSN)
	var metricsStore gateway.MetricsStore
	var queryStore gateway.QueryStore

	if err != nil {
		log.Printf("WARNING: ClickHouse unavailable (%v), using mock stores", err)
		metricsStore = &gateway.MockStore{}
		queryStore = &gateway.MockQueryStore{}
	} else {
		log.Printf("ClickHouse connected successfully")
		metricsStore = chStore
		queryStore = chStore
	}

	// Start gRPC server in a goroutine
	go startGRPC(cfg.GRPCAddr, metricsStore, cfg.APIKey)

	// Start HTTP server (blocking)
	startHTTP(cfg.HTTPAddr, queryStore, settingsStore)
}

func startHTTP(addr string, queryStore gateway.QueryStore, settingsStore *store.SQLiteStore) {
	httpServer := gateway.NewHTTPServer(queryStore, settingsStore)
	log.Printf("HTTP server listening on %s", addr)
	if err := httpServer.Run(addr); err != nil {
		log.Fatalf("HTTP server error: %v", err)
	}
}
```

**Step 4:** Verify build compiles

Run:
```bash
cd backend && go build ./cmd/server/
```
Expected: No errors

**Step 5:** Run all tests

Run:
```bash
cd backend && go test ./... -v -count=1
```
Expected: All tests PASS

**Step 6:** Commit

```bash
git add backend/internal/gateway/settings_handlers.go backend/internal/gateway/http_server.go backend/cmd/server/main.go
git commit -m "feat(backend): add settings REST API endpoints with SQLite storage"
```

---

### Task 3: Install shadcn/ui Components and Add Settings Types

**Files:**
- Modify: `dashboard/types/index.ts`
- Modify: `dashboard/lib/api.ts`
- New shadcn components via CLI: tabs, dialog, select, switch, label, sonner

**Description:**
Install the required shadcn/ui components for the settings page. Add TypeScript types and API client functions for all settings endpoints.

**Step 1:** Install shadcn/ui components

Run (from `dashboard/` directory):
```bash
cd dashboard && npx shadcn@latest add tabs dialog select switch label sonner -y
```

**Step 2:** Add Toaster to the root layout

Modify `dashboard/app/layout.tsx` — add `<Toaster />` from sonner inside the body:

```tsx
import { Toaster } from "@/components/ui/sonner";

// Inside the body tag, after {children}:
<Toaster />
```

**Step 3:** Add settings types to `dashboard/types/index.ts`

Append these interfaces:

```typescript
export interface ClusterConfig {
  id: string;
  name: string;
  endpoint: string;
  token: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface AlertThreshold {
  id: string;
  cluster_id: string;
  namespace: string;
  threshold: number;
  period: "daily" | "weekly";
  severity: "warning" | "critical";
  enabled: boolean;
  created_at: string;
  updated_at: string;
}

export interface UserPreferences {
  user_id: string;
  default_cluster: string;
  time_range: "7d" | "14d" | "30d";
  theme: "light" | "dark" | "system";
  updated_at: string;
}
```

**Step 4:** Add settings API functions to `dashboard/lib/api.ts`

Append these functions (using the existing `fetchJSON` helper and `API_URL` constant):

```typescript
// ---- Settings: Clusters ----

export function listClusters(): Promise<ClusterConfig[]> {
  return fetchJSON<ClusterConfig[]>("/api/v1/settings/clusters");
}

export function createCluster(data: {
  name: string;
  endpoint: string;
  token?: string;
}): Promise<ClusterConfig> {
  return fetch(`${API_URL}/api/v1/settings/clusters`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  }).then(handleResponse<ClusterConfig>);
}

export function updateCluster(
  id: string,
  data: { name: string; endpoint: string; token?: string; is_active: boolean }
): Promise<ClusterConfig> {
  return fetch(`${API_URL}/api/v1/settings/clusters/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  }).then(handleResponse<ClusterConfig>);
}

export function deleteCluster(id: string): Promise<void> {
  return fetch(`${API_URL}/api/v1/settings/clusters/${id}`, {
    method: "DELETE",
  }).then((res) => {
    if (!res.ok) throw new Error(`API error ${res.status}: ${res.statusText}`);
  });
}

// ---- Settings: Alert Thresholds ----

export function listAlertThresholds(): Promise<AlertThreshold[]> {
  return fetchJSON<AlertThreshold[]>("/api/v1/settings/alerts");
}

export function createAlertThreshold(data: {
  cluster_id: string;
  namespace: string;
  threshold: number;
  period: string;
  severity: string;
}): Promise<AlertThreshold> {
  return fetch(`${API_URL}/api/v1/settings/alerts`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  }).then(handleResponse<AlertThreshold>);
}

export function updateAlertThreshold(
  id: string,
  data: {
    cluster_id: string;
    namespace: string;
    threshold: number;
    period: string;
    severity: string;
    enabled: boolean;
  }
): Promise<AlertThreshold> {
  return fetch(`${API_URL}/api/v1/settings/alerts/${id}`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  }).then(handleResponse<AlertThreshold>);
}

export function deleteAlertThreshold(id: string): Promise<void> {
  return fetch(`${API_URL}/api/v1/settings/alerts/${id}`, {
    method: "DELETE",
  }).then((res) => {
    if (!res.ok) throw new Error(`API error ${res.status}: ${res.statusText}`);
  });
}

// ---- Settings: Preferences ----

export function getPreferences(userID: string): Promise<UserPreferences> {
  return fetchJSON<UserPreferences>(
    `/api/v1/settings/preferences?user_id=${encodeURIComponent(userID)}`
  );
}

export function updatePreferences(data: {
  user_id: string;
  default_cluster: string;
  time_range: string;
  theme: string;
}): Promise<UserPreferences> {
  return fetch(`${API_URL}/api/v1/settings/preferences`, {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  }).then(handleResponse<UserPreferences>);
}
```

Also add this helper near the top of `api.ts` (after `fetchJSON`):

```typescript
async function handleResponse<T>(res: Response): Promise<T> {
  if (!res.ok) {
    throw new Error(`API error ${res.status}: ${res.statusText}`);
  }
  return res.json() as Promise<T>;
}
```

**Step 5:** Verify TypeScript compiles

Run:
```bash
cd dashboard && npx tsc --noEmit
```
Expected: No errors

**Step 6:** Commit

```bash
git add dashboard/components/ui/ dashboard/types/index.ts dashboard/lib/api.ts dashboard/app/layout.tsx dashboard/package.json dashboard/package-lock.json
git commit -m "feat(dashboard): add settings types, API client, and shadcn components"
```

---

### Task 4: Settings Page Layout with Tabs and Navigation

**Files:**
- Create: `dashboard/app/dashboard/settings/page.tsx`
- Modify: `dashboard/app/dashboard/layout.tsx` (add Settings nav link)

**Description:**
Create the settings page with a tab-based layout. Add a Settings gear icon link to the dashboard header. Initially each tab renders a placeholder that will be filled in subsequent tasks.

**Step 1:** Add Settings nav link to `dashboard/app/dashboard/layout.tsx`

Add a `Link` to `/dashboard/settings` with a gear icon in the header, between the logo area and the user info:

```tsx
import Link from "next/link";
import { Settings } from "lucide-react";

// In the header, add navigation links between logo and user area:
<nav className="flex items-center gap-1">
  <Link
    href="/dashboard"
    className="rounded-md px-3 py-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
  >
    Dashboard
  </Link>
  <Link
    href="/dashboard/settings"
    className="rounded-md px-3 py-1.5 text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
  >
    <Settings className="inline size-4 mr-1" />
    Settings
  </Link>
</nav>
```

**Step 2:** Create `dashboard/app/dashboard/settings/page.tsx`

```tsx
"use client";

import { useSearchParams, useRouter } from "next/navigation";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { ClustersTab } from "@/components/settings/clusters-tab";
import { AlertsTab } from "@/components/settings/alerts-tab";
import { ProfileTab } from "@/components/settings/profile-tab";
import { PreferencesTab } from "@/components/settings/preferences-tab";

const TABS = ["clusters", "alerts", "profile", "preferences"] as const;
type TabValue = (typeof TABS)[number];

export default function SettingsPage() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const currentTab = (searchParams.get("tab") as TabValue) || "clusters";

  function handleTabChange(value: string) {
    router.replace(`/dashboard/settings?tab=${value}`, { scroll: false });
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Settings</h1>
        <p className="text-muted-foreground">
          Manage clusters, alerts, and preferences.
        </p>
      </div>

      <Tabs value={currentTab} onValueChange={handleTabChange}>
        <TabsList>
          <TabsTrigger value="clusters">Clusters</TabsTrigger>
          <TabsTrigger value="alerts">Alerts</TabsTrigger>
          <TabsTrigger value="profile">Profile</TabsTrigger>
          <TabsTrigger value="preferences">Preferences</TabsTrigger>
        </TabsList>

        <TabsContent value="clusters" className="mt-6">
          <ClustersTab />
        </TabsContent>
        <TabsContent value="alerts" className="mt-6">
          <AlertsTab />
        </TabsContent>
        <TabsContent value="profile" className="mt-6">
          <ProfileTab />
        </TabsContent>
        <TabsContent value="preferences" className="mt-6">
          <PreferencesTab />
        </TabsContent>
      </Tabs>
    </div>
  );
}
```

**Step 3:** Create placeholder tab components

Create these 4 files with minimal placeholder content so the page compiles:

`dashboard/components/settings/clusters-tab.tsx`:
```tsx
"use client";
export function ClustersTab() {
  return <div>Clusters settings — coming soon</div>;
}
```

`dashboard/components/settings/alerts-tab.tsx`:
```tsx
"use client";
export function AlertsTab() {
  return <div>Alert thresholds — coming soon</div>;
}
```

`dashboard/components/settings/profile-tab.tsx`:
```tsx
"use client";
export function ProfileTab() {
  return <div>Profile — coming soon</div>;
}
```

`dashboard/components/settings/preferences-tab.tsx`:
```tsx
"use client";
export function PreferencesTab() {
  return <div>Preferences — coming soon</div>;
}
```

**Step 4:** Verify TypeScript compiles and page renders

Run:
```bash
cd dashboard && npx tsc --noEmit
```
Expected: No errors

**Step 5:** Commit

```bash
git add dashboard/app/dashboard/settings/ dashboard/app/dashboard/layout.tsx dashboard/components/settings/
git commit -m "feat(dashboard): add settings page with tab layout and navigation"
```

---

### Task 5: Clusters Tab

**Files:**
- Rewrite: `dashboard/components/settings/clusters-tab.tsx`

**Description:**
Build the Clusters tab with a table listing clusters, an "Add Cluster" button that opens a Dialog modal form, inline active/inactive toggle, and edit/delete actions.

**Step 1:** Implement the full `clusters-tab.tsx`

```tsx
"use client";

import { useCallback, useEffect, useState } from "react";
import { Plus, Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  listClusters,
  createCluster,
  updateCluster,
  deleteCluster,
} from "@/lib/api";
import type { ClusterConfig } from "@/types";

interface ClusterFormData {
  name: string;
  endpoint: string;
  token: string;
}

const EMPTY_FORM: ClusterFormData = { name: "", endpoint: "", token: "" };

export function ClustersTab() {
  const [clusters, setClusters] = useState<ClusterConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<ClusterFormData>(EMPTY_FORM);
  const [saving, setSaving] = useState(false);

  const fetchClusters = useCallback(async () => {
    try {
      const data = await listClusters();
      setClusters(data);
    } catch {
      toast.error("Failed to load clusters");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchClusters();
  }, [fetchClusters]);

  function openCreate() {
    setEditingId(null);
    setForm(EMPTY_FORM);
    setDialogOpen(true);
  }

  function openEdit(cluster: ClusterConfig) {
    setEditingId(cluster.id);
    setForm({
      name: cluster.name,
      endpoint: cluster.endpoint,
      token: cluster.token,
    });
    setDialogOpen(true);
  }

  async function handleSave() {
    if (!form.name || !form.endpoint) {
      toast.error("Name and endpoint are required");
      return;
    }
    setSaving(true);
    try {
      if (editingId) {
        const existing = clusters.find((c) => c.id === editingId);
        await updateCluster(editingId, {
          ...form,
          is_active: existing?.is_active ?? true,
        });
        toast.success("Cluster updated");
      } else {
        await createCluster(form);
        toast.success("Cluster added");
      }
      setDialogOpen(false);
      fetchClusters();
    } catch {
      toast.error("Failed to save cluster");
    } finally {
      setSaving(false);
    }
  }

  async function handleToggleActive(cluster: ClusterConfig) {
    try {
      await updateCluster(cluster.id, {
        name: cluster.name,
        endpoint: cluster.endpoint,
        token: cluster.token,
        is_active: !cluster.is_active,
      });
      fetchClusters();
    } catch {
      toast.error("Failed to update cluster");
    }
  }

  async function handleDelete(id: string) {
    try {
      await deleteCluster(id);
      toast.success("Cluster removed");
      fetchClusters();
    } catch {
      toast.error("Failed to delete cluster");
    }
  }

  return (
    <>
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>Cluster Connections</CardTitle>
          <Button size="sm" onClick={openCreate}>
            <Plus className="size-4" />
            Add Cluster
          </Button>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="h-[200px] w-full animate-pulse rounded bg-muted" />
          ) : clusters.length === 0 ? (
            <div className="flex h-[200px] items-center justify-center text-muted-foreground">
              No clusters configured. Add one to get started.
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Name</TableHead>
                  <TableHead>Endpoint</TableHead>
                  <TableHead>Active</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {clusters.map((cluster) => (
                  <TableRow key={cluster.id}>
                    <TableCell className="font-medium">
                      {cluster.name}
                    </TableCell>
                    <TableCell className="font-mono text-sm text-muted-foreground">
                      {cluster.endpoint}
                    </TableCell>
                    <TableCell>
                      <Switch
                        checked={cluster.is_active}
                        onCheckedChange={() => handleToggleActive(cluster)}
                      />
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => openEdit(cluster)}
                        >
                          <Pencil className="size-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => handleDelete(cluster.id)}
                        >
                          <Trash2 className="size-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editingId ? "Edit Cluster" : "Add Cluster"}
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label htmlFor="cluster-name">Name</Label>
              <Input
                id="cluster-name"
                value={form.name}
                onChange={(e) =>
                  setForm((f) => ({ ...f, name: e.target.value }))
                }
                placeholder="production-us-east"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="cluster-endpoint">Endpoint</Label>
              <Input
                id="cluster-endpoint"
                value={form.endpoint}
                onChange={(e) =>
                  setForm((f) => ({ ...f, endpoint: e.target.value }))
                }
                placeholder="https://agent.example.com:50051"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="cluster-token">Token</Label>
              <Input
                id="cluster-token"
                type="password"
                value={form.token}
                onChange={(e) =>
                  setForm((f) => ({ ...f, token: e.target.value }))
                }
                placeholder="Optional authentication token"
              />
            </div>
          </div>
          <DialogFooter>
            <Button
              variant="outline"
              onClick={() => setDialogOpen(false)}
            >
              Cancel
            </Button>
            <Button onClick={handleSave} disabled={saving}>
              {saving ? "Saving..." : "Save"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
```

**Step 2:** Verify TypeScript compiles

Run:
```bash
cd dashboard && npx tsc --noEmit
```
Expected: No errors

**Step 3:** Commit

```bash
git add dashboard/components/settings/clusters-tab.tsx
git commit -m "feat(dashboard): implement clusters tab with CRUD and dialog form"
```

---

### Task 6: Alerts Tab

**Files:**
- Rewrite: `dashboard/components/settings/alerts-tab.tsx`

**Description:**
Build the Alerts tab with a table listing alert thresholds, "Add Alert" button with Dialog modal, inline enable/disable toggle, and edit/delete actions.

**Step 1:** Implement the full `alerts-tab.tsx`

```tsx
"use client";

import { useCallback, useEffect, useState } from "react";
import { Plus, Pencil, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  listAlertThresholds,
  listClusters,
  createAlertThreshold,
  updateAlertThreshold,
  deleteAlertThreshold,
} from "@/lib/api";
import type { AlertThreshold, ClusterConfig } from "@/types";

interface AlertFormData {
  cluster_id: string;
  namespace: string;
  threshold: string;
  period: string;
  severity: string;
}

const EMPTY_FORM: AlertFormData = {
  cluster_id: "",
  namespace: "",
  threshold: "",
  period: "weekly",
  severity: "warning",
};

export function AlertsTab() {
  const [alerts, setAlerts] = useState<AlertThreshold[]>([]);
  const [clusters, setClusters] = useState<ClusterConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<AlertFormData>(EMPTY_FORM);
  const [saving, setSaving] = useState(false);

  const fetchData = useCallback(async () => {
    try {
      const [alertData, clusterData] = await Promise.all([
        listAlertThresholds(),
        listClusters(),
      ]);
      setAlerts(alertData);
      setClusters(clusterData);
    } catch {
      toast.error("Failed to load alerts");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  function clusterName(id: string): string {
    return clusters.find((c) => c.id === id)?.name ?? id;
  }

  function openCreate() {
    setEditingId(null);
    setForm({
      ...EMPTY_FORM,
      cluster_id: clusters[0]?.id ?? "",
    });
    setDialogOpen(true);
  }

  function openEdit(alert: AlertThreshold) {
    setEditingId(alert.id);
    setForm({
      cluster_id: alert.cluster_id,
      namespace: alert.namespace,
      threshold: alert.threshold.toString(),
      period: alert.period,
      severity: alert.severity,
    });
    setDialogOpen(true);
  }

  async function handleSave() {
    const threshold = parseFloat(form.threshold);
    if (!form.cluster_id || !form.namespace || isNaN(threshold)) {
      toast.error("All fields are required");
      return;
    }
    setSaving(true);
    try {
      if (editingId) {
        const existing = alerts.find((a) => a.id === editingId);
        await updateAlertThreshold(editingId, {
          cluster_id: form.cluster_id,
          namespace: form.namespace,
          threshold,
          period: form.period,
          severity: form.severity,
          enabled: existing?.enabled ?? true,
        });
        toast.success("Alert threshold updated");
      } else {
        await createAlertThreshold({
          cluster_id: form.cluster_id,
          namespace: form.namespace,
          threshold,
          period: form.period,
          severity: form.severity,
        });
        toast.success("Alert threshold created");
      }
      setDialogOpen(false);
      fetchData();
    } catch {
      toast.error("Failed to save alert threshold");
    } finally {
      setSaving(false);
    }
  }

  async function handleToggleEnabled(alert: AlertThreshold) {
    try {
      await updateAlertThreshold(alert.id, {
        cluster_id: alert.cluster_id,
        namespace: alert.namespace,
        threshold: alert.threshold,
        period: alert.period,
        severity: alert.severity,
        enabled: !alert.enabled,
      });
      fetchData();
    } catch {
      toast.error("Failed to update alert");
    }
  }

  async function handleDelete(id: string) {
    try {
      await deleteAlertThreshold(id);
      toast.success("Alert threshold removed");
      fetchData();
    } catch {
      toast.error("Failed to delete alert");
    }
  }

  return (
    <>
      <Card>
        <CardHeader className="flex flex-row items-center justify-between">
          <CardTitle>Budget Alert Thresholds</CardTitle>
          <Button size="sm" onClick={openCreate} disabled={clusters.length === 0}>
            <Plus className="size-4" />
            Add Alert
          </Button>
        </CardHeader>
        <CardContent>
          {loading ? (
            <div className="h-[200px] w-full animate-pulse rounded bg-muted" />
          ) : alerts.length === 0 ? (
            <div className="flex h-[200px] items-center justify-center text-muted-foreground">
              {clusters.length === 0
                ? "Add a cluster first, then configure alert thresholds."
                : "No alert thresholds configured."}
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Cluster</TableHead>
                  <TableHead>Namespace</TableHead>
                  <TableHead className="text-right">Threshold</TableHead>
                  <TableHead>Period</TableHead>
                  <TableHead>Severity</TableHead>
                  <TableHead>Enabled</TableHead>
                  <TableHead className="text-right">Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {alerts.map((alert) => (
                  <TableRow key={alert.id}>
                    <TableCell>{clusterName(alert.cluster_id)}</TableCell>
                    <TableCell className="font-mono text-sm">
                      {alert.namespace}
                    </TableCell>
                    <TableCell className="text-right font-mono">
                      ${alert.threshold.toLocaleString()}
                    </TableCell>
                    <TableCell className="capitalize">{alert.period}</TableCell>
                    <TableCell>
                      <span
                        className={`inline-flex rounded-full px-2 py-0.5 text-xs font-semibold ${
                          alert.severity === "critical"
                            ? "bg-red-100 text-red-800 dark:bg-red-900/50 dark:text-red-300"
                            : "bg-amber-100 text-amber-800 dark:bg-amber-900/50 dark:text-amber-300"
                        }`}
                      >
                        {alert.severity}
                      </span>
                    </TableCell>
                    <TableCell>
                      <Switch
                        checked={alert.enabled}
                        onCheckedChange={() => handleToggleEnabled(alert)}
                      />
                    </TableCell>
                    <TableCell className="text-right">
                      <div className="flex justify-end gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => openEdit(alert)}
                        >
                          <Pencil className="size-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => handleDelete(alert.id)}
                        >
                          <Trash2 className="size-4" />
                        </Button>
                      </div>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>
              {editingId ? "Edit Alert Threshold" : "Add Alert Threshold"}
            </DialogTitle>
          </DialogHeader>
          <div className="space-y-4 py-4">
            <div className="space-y-2">
              <Label>Cluster</Label>
              <Select
                value={form.cluster_id}
                onValueChange={(v) =>
                  setForm((f) => ({ ...f, cluster_id: v }))
                }
              >
                <SelectTrigger>
                  <SelectValue placeholder="Select cluster" />
                </SelectTrigger>
                <SelectContent>
                  {clusters.map((c) => (
                    <SelectItem key={c.id} value={c.id}>
                      {c.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="alert-namespace">Namespace</Label>
              <Input
                id="alert-namespace"
                value={form.namespace}
                onChange={(e) =>
                  setForm((f) => ({ ...f, namespace: e.target.value }))
                }
                placeholder="ml-training"
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="alert-threshold">Threshold ($)</Label>
              <Input
                id="alert-threshold"
                type="number"
                value={form.threshold}
                onChange={(e) =>
                  setForm((f) => ({ ...f, threshold: e.target.value }))
                }
                placeholder="5000"
              />
            </div>
            <div className="grid grid-cols-2 gap-4">
              <div className="space-y-2">
                <Label>Period</Label>
                <Select
                  value={form.period}
                  onValueChange={(v) =>
                    setForm((f) => ({ ...f, period: v }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="daily">Daily</SelectItem>
                    <SelectItem value="weekly">Weekly</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="space-y-2">
                <Label>Severity</Label>
                <Select
                  value={form.severity}
                  onValueChange={(v) =>
                    setForm((f) => ({ ...f, severity: v }))
                  }
                >
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="warning">Warning</SelectItem>
                    <SelectItem value="critical">Critical</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setDialogOpen(false)}>
              Cancel
            </Button>
            <Button onClick={handleSave} disabled={saving}>
              {saving ? "Saving..." : "Save"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
```

**Step 2:** Verify TypeScript compiles

Run:
```bash
cd dashboard && npx tsc --noEmit
```
Expected: No errors

**Step 3:** Commit

```bash
git add dashboard/components/settings/alerts-tab.tsx
git commit -m "feat(dashboard): implement alerts tab with CRUD and dialog form"
```

---

### Task 7: Profile Tab

**Files:**
- Rewrite: `dashboard/components/settings/profile-tab.tsx`

**Description:**
Build the Profile tab showing read-only user info from the NextAuth session (avatar, name, email) with a sign-out button.

**Step 1:** Implement `profile-tab.tsx`

```tsx
"use client";

import { useSession, signOut } from "next-auth/react";
import Image from "next/image";
import { LogOut } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";

export function ProfileTab() {
  const { data: session, status } = useSession();

  if (status === "loading") {
    return (
      <Card>
        <CardContent className="py-6">
          <div className="h-[200px] w-full animate-pulse rounded bg-muted" />
        </CardContent>
      </Card>
    );
  }

  if (!session?.user) {
    return (
      <Card>
        <CardContent className="py-6">
          <div className="flex h-[200px] items-center justify-center text-muted-foreground">
            Not signed in.
          </div>
        </CardContent>
      </Card>
    );
  }

  const { user } = session;

  return (
    <Card>
      <CardHeader>
        <CardTitle>User Profile</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="flex items-start gap-6">
          {user.image && (
            <Image
              src={user.image}
              alt=""
              width={80}
              height={80}
              className="rounded-full"
            />
          )}
          <div className="space-y-3">
            <div>
              <p className="text-sm text-muted-foreground">Name</p>
              <p className="text-lg font-medium">{user.name ?? "—"}</p>
            </div>
            <div>
              <p className="text-sm text-muted-foreground">Email</p>
              <p className="text-lg font-medium">{user.email ?? "—"}</p>
            </div>
            <Button
              variant="outline"
              size="sm"
              onClick={() => signOut({ callbackUrl: "/" })}
            >
              <LogOut className="size-4" />
              Sign Out
            </Button>
          </div>
        </div>
      </CardContent>
    </Card>
  );
}
```

**Step 2:** Verify TypeScript compiles

Run:
```bash
cd dashboard && npx tsc --noEmit
```

**Step 3:** Commit

```bash
git add dashboard/components/settings/profile-tab.tsx
git commit -m "feat(dashboard): implement profile tab with session info"
```

---

### Task 8: Preferences Tab

**Files:**
- Rewrite: `dashboard/components/settings/preferences-tab.tsx`

**Description:**
Build the Preferences tab with a form for default cluster (dropdown), time range (radio-like select), and theme (select). Save button with toast feedback.

**Step 1:** Implement `preferences-tab.tsx`

```tsx
"use client";

import { useCallback, useEffect, useState } from "react";
import { useSession } from "next-auth/react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { getPreferences, updatePreferences, listClusters } from "@/lib/api";
import type { ClusterConfig } from "@/types";

const TIME_RANGES = [
  { value: "7d", label: "Last 7 days" },
  { value: "14d", label: "Last 14 days" },
  { value: "30d", label: "Last 30 days" },
] as const;

const THEMES = [
  { value: "system", label: "System" },
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
] as const;

export function PreferencesTab() {
  const { data: session } = useSession();
  const userID = session?.user?.email ?? "";

  const [clusters, setClusters] = useState<ClusterConfig[]>([]);
  const [defaultCluster, setDefaultCluster] = useState("");
  const [timeRange, setTimeRange] = useState("7d");
  const [theme, setTheme] = useState("system");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);

  const fetchData = useCallback(async () => {
    if (!userID) return;
    try {
      const [prefs, clusterData] = await Promise.all([
        getPreferences(userID),
        listClusters(),
      ]);
      setDefaultCluster(prefs.default_cluster);
      setTimeRange(prefs.time_range);
      setTheme(prefs.theme);
      setClusters(clusterData);
    } catch {
      toast.error("Failed to load preferences");
    } finally {
      setLoading(false);
    }
  }, [userID]);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  async function handleSave() {
    setSaving(true);
    try {
      await updatePreferences({
        user_id: userID,
        default_cluster: defaultCluster,
        time_range: timeRange,
        theme,
      });
      toast.success("Preferences saved");
    } catch {
      toast.error("Failed to save preferences");
    } finally {
      setSaving(false);
    }
  }

  if (loading) {
    return (
      <Card>
        <CardContent className="py-6">
          <div className="h-[200px] w-full animate-pulse rounded bg-muted" />
        </CardContent>
      </Card>
    );
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Preferences</CardTitle>
      </CardHeader>
      <CardContent>
        <div className="max-w-md space-y-6">
          <div className="space-y-2">
            <Label>Default Cluster</Label>
            <Select value={defaultCluster} onValueChange={setDefaultCluster}>
              <SelectTrigger>
                <SelectValue placeholder="Select default cluster" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="">None</SelectItem>
                {clusters.map((c) => (
                  <SelectItem key={c.id} value={c.id}>
                    {c.name}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label>Default Time Range</Label>
            <Select value={timeRange} onValueChange={setTimeRange}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {TIME_RANGES.map((r) => (
                  <SelectItem key={r.value} value={r.value}>
                    {r.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="space-y-2">
            <Label>Theme</Label>
            <Select value={theme} onValueChange={setTheme}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {THEMES.map((t) => (
                  <SelectItem key={t.value} value={t.value}>
                    {t.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <Button onClick={handleSave} disabled={saving}>
            {saving ? "Saving..." : "Save Preferences"}
          </Button>
        </div>
      </CardContent>
    </Card>
  );
}
```

**Step 2:** Verify TypeScript compiles

Run:
```bash
cd dashboard && npx tsc --noEmit
```

**Step 3:** Verify full build succeeds

Run:
```bash
cd dashboard && npx next build
```
Expected: Build succeeds with `/dashboard/settings` route listed

**Step 4:** Commit

```bash
git add dashboard/components/settings/preferences-tab.tsx
git commit -m "feat(dashboard): implement preferences tab with save functionality"
```
