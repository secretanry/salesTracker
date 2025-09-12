package models

import (
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTransaction_Validation(t *testing.T) {
	tests := []struct {
		name        string
		transaction Transaction
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid income transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      100.50,
				Description: "Salary payment",
				Category:    "Income",
				Type:        "income",
				Date:        time.Now(),
			},
			expectError: false,
		},
		{
			name: "valid expense transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      50.00,
				Description: "Grocery shopping",
				Category:    "Food",
				Type:        "expense",
				Date:        time.Now(),
			},
			expectError: false,
		},
		{
			name: "zero amount transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      0.00,
				Description: "Free item",
				Category:    "Misc",
				Type:        "expense",
				Date:        time.Now(),
			},
			expectError: false,
		},
		{
			name: "negative amount transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      -10.00,
				Description: "Refund",
				Category:    "Misc",
				Type:        "expense",
				Date:        time.Now(),
			},
			expectError: true,
			errorMsg:    "amount cannot be negative",
		},
		{
			name: "invalid type transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      100.00,
				Description: "Test",
				Category:    "Test",
				Type:        "invalid",
				Date:        time.Now(),
			},
			expectError: true,
			errorMsg:    "type must be 'income' or 'expense'",
		},
		{
			name: "empty category transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      100.00,
				Description: "Test",
				Category:    "",
				Type:        "income",
				Date:        time.Now(),
			},
			expectError: true,
			errorMsg:    "category is required",
		},
		{
			name: "long description transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      100.00,
				Description: string(make([]byte, 501)), // 501 characters
				Category:    "Test",
				Type:        "income",
				Date:        time.Now(),
			},
			expectError: true,
			errorMsg:    "description cannot exceed 500 characters",
		},
		{
			name: "long category transaction",
			transaction: Transaction{
				ID:          uuid.New(),
				Amount:      100.00,
				Description: "Test",
				Category:    string(make([]byte, 101)), // 101 characters
				Type:        "income",
				Date:        time.Now(),
			},
			expectError: true,
			errorMsg:    "category cannot exceed 100 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTransaction(&tt.transaction)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestTransactionCreateRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     TransactionCreateRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid request",
			request: TransactionCreateRequest{
				Amount:      100.50,
				Description: "Test transaction",
				Category:    "Test",
				Type:        "income",
				Date:        "2024-01-15",
			},
			expectError: false,
		},
		{
			name: "negative amount",
			request: TransactionCreateRequest{
				Amount:      -10.00,
				Description: "Test",
				Category:    "Test",
				Type:        "income",
				Date:        "2024-01-15",
			},
			expectError: true,
			errorMsg:    "amount cannot be negative",
		},
		{
			name: "invalid date format",
			request: TransactionCreateRequest{
				Amount:      100.00,
				Description: "Test",
				Category:    "Test",
				Type:        "income",
				Date:        "invalid-date",
			},
			expectError: true,
			errorMsg:    "invalid date format",
		},
		{
			name: "invalid type",
			request: TransactionCreateRequest{
				Amount:      100.00,
				Description: "Test",
				Category:    "Test",
				Type:        "invalid",
				Date:        "2024-01-15",
			},
			expectError: true,
			errorMsg:    "type must be 'income' or 'expense'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTransactionCreateRequest(&tt.request)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func TestTransactionListRequest_Defaults(t *testing.T) {
	req := &TransactionListRequest{}

	if req.Page != 0 {
		t.Errorf("Expected Page to be 0, got %d", req.Page)
	}
	if req.PageSize != 0 {
		t.Errorf("Expected PageSize to be 0, got %d", req.PageSize)
	}
}

func TestAnalyticsRequest_Validation(t *testing.T) {
	tests := []struct {
		name        string
		request     AnalyticsRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid request",
			request: AnalyticsRequest{
				FromDate: "2024-01-01",
				ToDate:   "2024-01-31",
				GroupBy:  "day",
			},
			expectError: false,
		},
		{
			name: "invalid from date",
			request: AnalyticsRequest{
				FromDate: "invalid-date",
				ToDate:   "2024-01-31",
			},
			expectError: true,
			errorMsg:    "invalid from_date format",
		},
		{
			name: "invalid to date",
			request: AnalyticsRequest{
				FromDate: "2024-01-01",
				ToDate:   "invalid-date",
			},
			expectError: true,
			errorMsg:    "invalid to_date format",
		},
		{
			name: "invalid group by",
			request: AnalyticsRequest{
				FromDate: "2024-01-01",
				ToDate:   "2024-01-31",
				GroupBy:  "invalid",
			},
			expectError: true,
			errorMsg:    "invalid group_by",
		},
		{
			name: "invalid type filter",
			request: AnalyticsRequest{
				FromDate: "2024-01-01",
				ToDate:   "2024-01-31",
				Type:     "invalid",
			},
			expectError: true,
			errorMsg:    "invalid type filter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAnalyticsRequest(&tt.request)
			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

func validateTransaction(tx *Transaction) error {
	if tx.Amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}
	if tx.Category == "" {
		return fmt.Errorf("category is required")
	}
	if tx.Type != "income" && tx.Type != "expense" {
		return fmt.Errorf("type must be 'income' or 'expense'")
	}
	if len(tx.Description) > 500 {
		return fmt.Errorf("description cannot exceed 500 characters")
	}
	if len(tx.Category) > 100 {
		return fmt.Errorf("category cannot exceed 100 characters")
	}
	return nil
}

func validateTransactionCreateRequest(req *TransactionCreateRequest) error {
	if req.Amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		return fmt.Errorf("invalid date format")
	}
	if req.Type != "income" && req.Type != "expense" {
		return fmt.Errorf("type must be 'income' or 'expense'")
	}
	return nil
}

func validateAnalyticsRequest(req *AnalyticsRequest) error {
	if _, err := time.Parse("2006-01-02", req.FromDate); err != nil {
		return fmt.Errorf("invalid from_date format")
	}
	if _, err := time.Parse("2006-01-02", req.ToDate); err != nil {
		return fmt.Errorf("invalid to_date format")
	}
	if req.GroupBy != "" {
		validGroupBy := map[string]bool{
			"day": true, "week": true, "month": true, "category": true,
		}
		if !validGroupBy[req.GroupBy] {
			return fmt.Errorf("invalid group_by")
		}
	}
	if req.Type != "" && req.Type != "income" && req.Type != "expense" {
		return fmt.Errorf("invalid type filter")
	}
	return nil
}
