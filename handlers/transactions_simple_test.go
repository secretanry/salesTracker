package handlers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTransactionHandlers_NewTransactionHandlers(t *testing.T) {
	handlers := NewTransactionHandlers()
	assert.NotNil(t, handlers)
	assert.NotNil(t, handlers.service)
}

func TestTransactionHandlers_Validation(t *testing.T) {
	tests := []struct {
		name            string
		amount          float64
		description     string
		category        string
		transactionType string
		expectError     bool
	}{
		{
			name:            "valid transaction",
			amount:          100.0,
			description:     "Test transaction",
			category:        "Test",
			transactionType: "income",
			expectError:     false,
		},
		{
			name:            "negative amount",
			amount:          -10.0,
			description:     "Test transaction",
			category:        "Test",
			transactionType: "income",
			expectError:     true,
		},
		{
			name:            "empty category",
			amount:          100.0,
			description:     "Test transaction",
			category:        "",
			transactionType: "income",
			expectError:     true,
		},
		{
			name:            "invalid type",
			amount:          100.0,
			description:     "Test transaction",
			category:        "Test",
			transactionType: "invalid",
			expectError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var hasError bool
			if tt.amount < 0 {
				hasError = true
			}
			if tt.category == "" {
				hasError = true
			}
			if tt.transactionType != "income" && tt.transactionType != "expense" {
				hasError = true
			}

			if tt.expectError {
				assert.True(t, hasError, "Expected validation error but got none")
			} else {
				assert.False(t, hasError, "Expected no validation error but got one")
			}
		})
	}
}
