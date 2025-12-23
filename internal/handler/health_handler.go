package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wms/pkg/cache"
	"github.com/wms/pkg/database"
)

type HealthHandler struct {
	db    *database.PostgresDB
	cache *cache.RedisCache
}

func NewHealthHandler(db *database.PostgresDB, cache *cache.RedisCache) *HealthHandler {
	return &HealthHandler{
		db:    db,
		cache: cache,
	}
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status    string            `json:"status" example:"healthy"`
	Timestamp time.Time         `json:"timestamp"`
	Services  map[string]string `json:"services"`
}

// LiveResponse represents the liveness probe response
type LiveResponse struct {
	Status string `json:"status" example:"alive"`
}

// ReadyResponse represents the readiness probe response
type ReadyResponse struct {
	Status string `json:"status" example:"ready"`
	Reason string `json:"reason,omitempty" example:""`
}

// Health godoc
// @Summary      Health check
// @Description  Check the health status of the API and its dependencies
// @Tags         health
// @Produce      json
// @Success      200  {object}  HealthResponse
// @Failure      503  {object}  HealthResponse
// @Router       /health [get]
func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	services := make(map[string]string)
	allHealthy := true

	// Check PostgreSQL
	if err := h.db.Health(ctx); err != nil {
		services["postgres"] = "unhealthy"
		allHealthy = false
	} else {
		services["postgres"] = "healthy"
	}

	// Check Redis
	if err := h.cache.Health(ctx); err != nil {
		services["redis"] = "unhealthy"
		allHealthy = false
	} else {
		services["redis"] = "healthy"
	}

	response := HealthResponse{
		Timestamp: time.Now(),
		Services:  services,
	}

	if allHealthy {
		response.Status = "healthy"
		c.JSON(http.StatusOK, response)
	} else {
		response.Status = "unhealthy"
		c.JSON(http.StatusServiceUnavailable, response)
	}
}

// Live godoc
// @Summary      Liveness probe
// @Description  Simple liveness probe for Kubernetes
// @Tags         health
// @Produce      json
// @Success      200  {object}  LiveResponse
// @Router       /live [get]
func (h *HealthHandler) Live(c *gin.Context) {
	c.JSON(http.StatusOK, LiveResponse{
		Status: "alive",
	})
}

// Ready godoc
// @Summary      Readiness probe
// @Description  Readiness probe for Kubernetes
// @Tags         health
// @Produce      json
// @Success      200  {object}  ReadyResponse
// @Failure      503  {object}  ReadyResponse
// @Router       /ready [get]
func (h *HealthHandler) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	// Check if database is ready
	if err := h.db.Health(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, ReadyResponse{
			Status: "not ready",
			Reason: "database unavailable",
		})
		return
	}

	c.JSON(http.StatusOK, ReadyResponse{
		Status: "ready",
	})
}
