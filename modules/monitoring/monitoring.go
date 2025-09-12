package monitoring

import (
	"context"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/zlog"

	"base/modules/health"
)

var (
	logger             zerolog.Logger
	monitoringInstance *Monitoring
	initialized        bool // Flag to prevent duplicate initialization
)

type Monitoring struct {
	health *health.Checker
}

func (m *Monitoring) Init(errChan chan error) error {
	if initialized {
		monitoringInstance = m
		return nil
	}
	monitoringInstance = m
	m.health = health.NewChecker()

	zlog.Init()
	logger = zlog.Logger

	initialized = true
	return nil
}

func (m *Monitoring) SuccessfulMessage() string {
	return "Monitoring successfully initialized"
}

func (m *Monitoring) Shutdown(ctx context.Context) error {
	logger.Info().Msg("Shutting down monitoring")
	return nil
}

func GetLogger() zerolog.Logger {
	return logger
}

func (m *Monitoring) GetHealthChecker() *health.Checker {
	return m.health
}

func GetMonitoring() *Monitoring {
	return monitoringInstance
}

func ResetForTesting() {
	initialized = false
	monitoringInstance = nil
	logger = zerolog.Nop()
}

func LogInfo(message string) {
	logger.Info().Msg(message)
}

func LogError(err error, message string) {
	logger.Error().Err(err).Msg(message)
}

func LogWithFields(fields map[string]interface{}, message string) {
	event := logger.Info()
	for k, v := range fields {
		event = event.Interface(k, v)
	}
	event.Msg(message)
}
