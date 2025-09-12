package config

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/config"
)

var conf *Config

type Config struct {
	*config.Config
	AppPort     int    `mapstructure:"APP_PORT"`
	RunMode     string `mapstructure:"RUN_MODE"`
	Environment string `mapstructure:"ENVIRONMENT"`

	DbType         string `mapstructure:"DB_TYPE"`
	DbHost         string `mapstructure:"DB_HOST"`
	DbPort         int    `mapstructure:"DB_PORT"`
	DbUser         string `mapstructure:"DB_USER"`
	DbPass         string `mapstructure:"DB_PASS"`
	DbName         string `mapstructure:"DB_NAME"`
	DbSSLMode      string `mapstructure:"DB_SSL_MODE"`
	DbMaxConns     int    `mapstructure:"DB_MAX_CONNS"`
	DbMaxIdleConns int    `mapstructure:"DB_MAX_IDLE_CONNS"`

	DbSlaveHosts  []string `mapstructure:"DB_SLAVE_HOSTS"`
	DbSlavePorts  []int    `mapstructure:"DB_SLAVE_PORTS"`
	DbSlaveUsers  []string `mapstructure:"DB_SLAVE_USERS"`
	DbSlavePasses []string `mapstructure:"DB_SLAVE_PASSES"`
	DbSlaveNames  []string `mapstructure:"DB_SLAVE_NAMES"`

	LogLevel  string `mapstructure:"LOG_LEVEL"`
	LogFormat string `mapstructure:"LOG_FORMAT"`

	AnalyticsCacheTTL   int    `mapstructure:"ANALYTICS_CACHE_TTL"`
	MaxAnalyticsPeriod  int    `mapstructure:"MAX_ANALYTICS_PERIOD"`
	DefaultPageSize     int    `mapstructure:"DEFAULT_PAGE_SIZE"`
	MaxPageSize         int    `mapstructure:"MAX_PAGE_SIZE"`
	CSVExportMaxRecords int    `mapstructure:"CSV_EXPORT_MAX_RECORDS"`
	CSVExportPath       string `mapstructure:"CSV_EXPORT_PATH"`
}

func (c *Config) Init(_ chan error) error {
	c.Config = config.New()

	c.setDefaults()

	configFile := c.getConfigFile()
	if err := c.Config.Load(configFile); err != nil {
		return fmt.Errorf("error loading config from %s: %v", configFile, err)
	}

	if err := c.Config.Unmarshal(c); err != nil {
		return fmt.Errorf("unable to decode into struct: %v", err)
	}

	if err := c.validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	conf = c
	return nil
}

func (c *Config) setDefaults() {
	if c.AppPort == 0 {
		c.AppPort = 8080
	}
	if c.RunMode == "" {
		c.RunMode = "development"
	}
	if c.Environment == "" {
		c.Environment = "development"
	}

	if c.DbType == "" {
		c.DbType = "postgres"
	}
	if c.DbHost == "" {
		c.DbHost = "localhost"
	}
	if c.DbPort == 0 {
		c.DbPort = 5432
	}
	if c.DbUser == "" {
		c.DbUser = "postgres"
	}
	if c.DbName == "" {
		c.DbName = "salestracker"
	}
	if c.DbSSLMode == "" {
		c.DbSSLMode = "disable"
	}
	if c.DbMaxConns == 0 {
		c.DbMaxConns = 25
	}
	if c.DbMaxIdleConns == 0 {
		c.DbMaxIdleConns = 5
	}

	if c.LogLevel == "" {
		c.LogLevel = "info"
	}
	if c.LogFormat == "" {
		c.LogFormat = "json"
	}

	if c.AnalyticsCacheTTL == 0 {
		c.AnalyticsCacheTTL = 300 // 5 minutes
	}
	if c.MaxAnalyticsPeriod == 0 {
		c.MaxAnalyticsPeriod = 365 // 1 year in days
	}
	if c.DefaultPageSize == 0 {
		c.DefaultPageSize = 20
	}
	if c.MaxPageSize == 0 {
		c.MaxPageSize = 1000
	}
	if c.CSVExportMaxRecords == 0 {
		c.CSVExportMaxRecords = 10000
	}
	if c.CSVExportPath == "" {
		c.CSVExportPath = "./data/exports"
	}
}

func (c *Config) validate() error {
	validEnvironments := []string{"development", "staging", "production"}
	if !contains(validEnvironments, c.Environment) {
		return fmt.Errorf("invalid environment: %s, must be one of %v", c.Environment, validEnvironments)
	}

	validRunModes := []string{"development", "production"}
	if !contains(validRunModes, c.RunMode) {
		return fmt.Errorf("invalid run mode: %s, must be one of %v", c.RunMode, validRunModes)
	}

	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.LogLevel) {
		return fmt.Errorf("invalid log level: %s, must be one of %v", c.LogLevel, validLogLevels)
	}

	validLogFormats := []string{"json", "console"}
	if !contains(validLogFormats, c.LogFormat) {
		return fmt.Errorf("invalid log format: %s, must be one of %v", c.LogFormat, validLogFormats)
	}

	if c.Environment == "production" {
		if c.DbPass == "" {
			return fmt.Errorf("database password is required in production")
		}
	}

	return nil
}

func (c *Config) getConfigFile() string {
	env := c.Environment
	if env == "" {
		env = "development" // default
	}

	switch env {
	case "production":
		return "configs/production.env"
	case "staging":
		return "configs/staging.env"
	case "development":
		return "configs/development.env"
	default:
		return "configs/development.env"
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (c *Config) SuccessfulMessage() string {
	return "Config successfully initialized"
}

func (c *Config) Shutdown(_ context.Context) error {
	return nil
}

func GetConfig() *Config {
	return conf
}
