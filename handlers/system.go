package handlers

import (
	"net/http"
	"time"

	"base/modules/context"
	"base/modules/health"
	"base/modules/monitoring"
)

func HealthCheck(ctx *context.ApiContext) {
	status := health.HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
		Services:  make(map[string]string),
	}

	mon := monitoring.GetMonitoring()
	if mon == nil {
		status.Status = "unhealthy"
		status.Services["monitoring"] = "not initialized"
		ctx.JSON(http.StatusServiceUnavailable, status)
		return
	}

	healthChecker := mon.GetHealthChecker()

	if err := healthChecker.CheckDatabaseHealth(); err != nil {
		status.Status = "unhealthy"
		status.Services["database"] = "error"
	} else {
		status.Services["database"] = "healthy"
	}

	if status.Status == "healthy" {
		ctx.JSON(http.StatusOK, status)
	} else {
		ctx.JSON(http.StatusServiceUnavailable, status)
	}
}

func ReadinessCheck(ctx *context.ApiContext) {
	status := health.HealthStatus{
		Status:    "ready",
		Timestamp: time.Now().Format(time.RFC3339),
		Services:  make(map[string]string),
	}

	mon := monitoring.GetMonitoring()
	if mon == nil {
		status.Status = "not ready"
		status.Services["monitoring"] = "not initialized"
		ctx.JSON(http.StatusServiceUnavailable, status)
		return
	}

	healthChecker := mon.GetHealthChecker()

	if err := healthChecker.CheckDatabaseHealth(); err != nil {
		status.Status = "not ready"
		status.Services["database"] = "not available"
		ctx.JSON(http.StatusServiceUnavailable, status)
		return
	}

	status.Services["database"] = "ready"
	ctx.JSON(http.StatusOK, status)
}

func LivenessCheck(ctx *context.ApiContext) {
	status := health.HealthStatus{
		Status:    "alive",
		Timestamp: time.Now().Format(time.RFC3339),
		Services:  make(map[string]string),
	}

	status.Services["application"] = "running"
	ctx.JSON(http.StatusOK, status)
}
