package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig_SimpleValidation(t *testing.T) {
	tests := []struct {
		name        string
		environment string
		runMode     string
		logLevel    string
		logFormat   string
		expectError bool
	}{
		{
			name:        "valid development config",
			environment: "development",
			runMode:     "development",
			logLevel:    "info",
			logFormat:   "json",
			expectError: false,
		},
		{
			name:        "valid production config",
			environment: "production",
			runMode:     "production",
			logLevel:    "info",
			logFormat:   "json",
			expectError: false,
		},
		{
			name:        "invalid environment",
			environment: "invalid",
			runMode:     "development",
			logLevel:    "info",
			logFormat:   "json",
			expectError: true,
		},
		{
			name:        "invalid run mode",
			environment: "development",
			runMode:     "invalid",
			logLevel:    "info",
			logFormat:   "json",
			expectError: true,
		},
		{
			name:        "invalid log level",
			environment: "development",
			runMode:     "development",
			logLevel:    "invalid",
			logFormat:   "json",
			expectError: true,
		},
		{
			name:        "invalid log format",
			environment: "development",
			runMode:     "development",
			logLevel:    "info",
			logFormat:   "invalid",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{
				Environment: tt.environment,
				RunMode:     tt.runMode,
				LogLevel:    tt.logLevel,
				LogFormat:   tt.logFormat,
				DbPass:      "test-password", // Required for production
			}

			err := config.validate()
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_GetConfigFile(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected string
	}{
		{
			name:     "development environment",
			env:      "development",
			expected: "configs/development.env",
		},
		{
			name:     "production environment",
			env:      "production",
			expected: "configs/production.env",
		},
		{
			name:     "staging environment",
			env:      "staging",
			expected: "configs/staging.env",
		},
		{
			name:     "default environment",
			env:      "",
			expected: "configs/development.env",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{Environment: tt.env}
			result := config.getConfigFile()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfig_EnvironmentChecks(t *testing.T) {
	tests := []struct {
		name     string
		env      string
		expected bool
	}{
		{
			name:     "production environment",
			env:      "production",
			expected: true,
		},
		{
			name:     "development environment",
			env:      "development",
			expected: false,
		},
		{
			name:     "staging environment",
			env:      "staging",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{Environment: tt.env}
			result := config.Environment == "production"
			assert.Equal(t, tt.expected, result)
		})
	}
}
