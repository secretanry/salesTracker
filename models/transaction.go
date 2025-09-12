package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Amount      float64   `json:"amount" db:"amount"`
	Description string    `json:"description" db:"description"`
	Category    string    `json:"category" db:"category"`
	Type        string    `json:"type" db:"type"`
	Date        time.Time `json:"date" db:"date"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type TransactionCreateRequest struct {
	Amount      float64 `json:"amount" validate:"required,min=0"`
	Description string  `json:"description" validate:"max=500"`
	Category    string  `json:"category" validate:"required,max=100"`
	Type        string  `json:"type" validate:"required,oneof=income expense"`
	Date        string  `json:"date" validate:"required"`
}

type TransactionUpdateRequest struct {
	Amount      *float64 `json:"amount,omitempty" validate:"omitempty,min=0"`
	Description *string  `json:"description,omitempty" validate:"omitempty,max=500"`
	Category    *string  `json:"category,omitempty" validate:"omitempty,max=100"`
	Type        *string  `json:"type,omitempty" validate:"omitempty,oneof=income expense"`
	Date        *string  `json:"date,omitempty"`
}

type TransactionListRequest struct {
	Page     int    `json:"page" form:"page" validate:"min=1"`
	PageSize int    `json:"page_size" form:"page_size" validate:"min=1,max=1000"`
	Category string `json:"category" form:"category"`
	Type     string `json:"type" form:"type" validate:"omitempty,oneof=income expense"`
	FromDate string `json:"from_date" form:"from_date"`
	ToDate   string `json:"to_date" form:"to_date"`
	SortBy   string `json:"sort_by" form:"sort_by" validate:"omitempty,oneof=date amount category type created_at"`
	SortDir  string `json:"sort_dir" form:"sort_dir" validate:"omitempty,oneof=asc desc"`
}

type TransactionListResponse struct {
	Transactions []Transaction `json:"transactions"`
	Total        int64         `json:"total"`
	Page         int           `json:"page"`
	PageSize     int           `json:"page_size"`
	TotalPages   int           `json:"total_pages"`
}

type AnalyticsRequest struct {
	FromDate string `json:"from_date" form:"from_date" validate:"required"`
	ToDate   string `json:"to_date" form:"to_date" validate:"required"`
	Category string `json:"category" form:"category"`
	Type     string `json:"type" form:"type" validate:"omitempty,oneof=income expense"`
	GroupBy  string `json:"group_by" form:"group_by" validate:"omitempty,oneof=day week month category"`
}

type AnalyticsResponse struct {
	Summary AnalyticsSummary `json:"summary"`
	Data    []AnalyticsData  `json:"data"`
}

type AnalyticsSummary struct {
	TotalAmount   float64 `json:"total_amount"`
	AverageAmount float64 `json:"average_amount"`
	Count         int64   `json:"count"`
	MedianAmount  float64 `json:"median_amount"`
	Percentile90  float64 `json:"percentile_90"`
	MinAmount     float64 `json:"min_amount"`
	MaxAmount     float64 `json:"max_amount"`
	IncomeTotal   float64 `json:"income_total"`
	ExpenseTotal  float64 `json:"expense_total"`
	NetAmount     float64 `json:"net_amount"`
}

type AnalyticsData struct {
	Period       string  `json:"period"`
	Category     string  `json:"category,omitempty"`
	Type         string  `json:"type,omitempty"`
	Amount       float64 `json:"amount"`
	Count        int64   `json:"count"`
	Average      float64 `json:"average"`
	Median       float64 `json:"median"`
	Percentile90 float64 `json:"percentile_90"`
}

type CSVExportRequest struct {
	FromDate string `json:"from_date" form:"from_date" validate:"required"`
	ToDate   string `json:"to_date" form:"to_date" validate:"required"`
	Category string `json:"category" form:"category"`
	Type     string `json:"type" form:"type" validate:"omitempty,oneof=income expense"`
	Format   string `json:"format" form:"format" validate:"omitempty,oneof=csv json"`
}
