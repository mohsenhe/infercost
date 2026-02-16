package gateway

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// QueryStore defines the interface for reading aggregated data for the REST API.
type QueryStore interface {
	GetClusterOverview(clusterID string, days int) (map[string]interface{}, error)
	GetNamespaceCosts(clusterID string, days int) ([]map[string]interface{}, error)
	GetWorkloadCosts(clusterID, namespace string, days int) ([]map[string]interface{}, error)
	GetGPUUtilization(clusterID string, hours int) ([]map[string]interface{}, error)
}

// NewHTTPServer creates a Gin engine with all REST API routes registered.
// queryStore may be nil; if so, data endpoints return 503.
func NewHTTPServer(queryStore QueryStore) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	api := r.Group("/api/v1")
	{
		api.GET("/clusters/:clusterId/overview", clusterOverviewHandler(queryStore))
		api.GET("/clusters/:clusterId/namespaces", namespaceCostsHandler(queryStore))
		api.GET("/clusters/:clusterId/namespaces/:namespace/workloads", workloadCostsHandler(queryStore))
		api.GET("/clusters/:clusterId/gpu-utilization", gpuUtilizationHandler(queryStore))
	}

	return r
}

func clusterOverviewHandler(store QueryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "store not available"})
			return
		}
		clusterID := c.Param("clusterId")
		days := queryIntParam(c, "days", 7)

		data, err := store.GetClusterOverview(clusterID, days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	}
}

func namespaceCostsHandler(store QueryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "store not available"})
			return
		}
		clusterID := c.Param("clusterId")
		days := queryIntParam(c, "days", 7)

		data, err := store.GetNamespaceCosts(clusterID, days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	}
}

func workloadCostsHandler(store QueryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "store not available"})
			return
		}
		clusterID := c.Param("clusterId")
		namespace := c.Param("namespace")
		days := queryIntParam(c, "days", 7)

		data, err := store.GetWorkloadCosts(clusterID, namespace, days)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	}
}

func gpuUtilizationHandler(store QueryStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		if store == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "store not available"})
			return
		}
		clusterID := c.Param("clusterId")
		hours := queryIntParam(c, "hours", 24)

		data, err := store.GetGPUUtilization(clusterID, hours)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, data)
	}
}

// queryIntParam reads an integer query parameter with a default fallback.
func queryIntParam(c *gin.Context, key string, defaultVal int) int {
	s := c.Query(key)
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}
