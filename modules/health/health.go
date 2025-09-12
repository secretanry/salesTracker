package health

import (
	"context"
	"fmt"
)

type HealthChecker interface {
	HealthCheck(context.Context) error
}

type HealthStatus struct {
	Status    string            `json:"status"`
	Timestamp string            `json:"timestamp"`
	Services  map[string]string `json:"services"`
}

type Checker struct {
	database HealthChecker
}

func NewChecker() *Checker {
	return &Checker{}
}

func (c *Checker) SetDatabase(checker HealthChecker) {
	c.database = checker
}

func (c *Checker) CheckDatabaseHealth() error {
	if c.database == nil {
		return fmt.Errorf("database not initialized")
	}
	return c.database.HealthCheck(context.Background())
}
