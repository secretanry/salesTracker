package services

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"base/models"
	"base/repositories"
)

type TransactionService struct {
	repo *repositories.TransactionRepository
}

func NewTransactionService() *TransactionService {
	return &TransactionService{
		repo: repositories.NewTransactionRepository(),
	}
}

func (s *TransactionService) Create(ctx context.Context, req *models.TransactionCreateRequest) (*models.Transaction, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %v", err)
	}

	if req.Amount < 0 {
		return nil, fmt.Errorf("amount cannot be negative")
	}

	tx := &models.Transaction{
		ID:          uuid.New(),
		Amount:      req.Amount,
		Description: req.Description,
		Category:    req.Category,
		Type:        req.Type,
		Date:        date,
	}

	err = s.repo.Create(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %v", err)
	}

	return tx, nil
}

func (s *TransactionService) GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	tx, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return tx, nil
}

func (s *TransactionService) Update(ctx context.Context, id uuid.UUID, req *models.TransactionUpdateRequest) (*models.Transaction, error) {
	tx, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Amount != nil {
		if *req.Amount < 0 {
			return nil, fmt.Errorf("amount cannot be negative")
		}
		tx.Amount = *req.Amount
	}

	if req.Description != nil {
		tx.Description = *req.Description
	}

	if req.Category != nil {
		tx.Category = *req.Category
	}

	if req.Type != nil {
		tx.Type = *req.Type
	}

	if req.Date != nil {
		date, err := time.Parse("2006-01-02", *req.Date)
		if err != nil {
			return nil, fmt.Errorf("invalid date format: %v", err)
		}
		tx.Date = date
	}

	err = s.repo.Update(ctx, tx)
	if err != nil {
		return nil, fmt.Errorf("failed to update transaction: %v", err)
	}

	return tx, nil
}

func (s *TransactionService) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to delete transaction: %v", err)
	}

	return nil
}

func (s *TransactionService) List(ctx context.Context, req *models.TransactionListRequest) (*models.TransactionListResponse, error) {
	if req.Page == 0 {
		req.Page = 1
	}
	if req.PageSize == 0 {
		req.PageSize = 20
	}

	if req.PageSize > 1000 {
		req.PageSize = 1000
	}

	validSortFields := map[string]bool{
		"date": true, "amount": true, "category": true, "type": true, "created_at": true,
	}
	if req.SortBy != "" && !validSortFields[req.SortBy] {
		return nil, fmt.Errorf("invalid sort_by field: %s", req.SortBy)
	}

	if req.SortDir != "" && req.SortDir != "asc" && req.SortDir != "desc" {
		return nil, fmt.Errorf("invalid sort_dir: %s", req.SortDir)
	}

	if req.Type != "" && req.Type != "income" && req.Type != "expense" {
		return nil, fmt.Errorf("invalid type filter: %s", req.Type)
	}

	if req.FromDate != "" {
		if _, err := time.Parse("2006-01-02", req.FromDate); err != nil {
			return nil, fmt.Errorf("invalid from_date format: %v", err)
		}
	}
	if req.ToDate != "" {
		if _, err := time.Parse("2006-01-02", req.ToDate); err != nil {
			return nil, fmt.Errorf("invalid to_date format: %v", err)
		}
	}

	response, err := s.repo.List(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %v", err)
	}

	return response, nil
}

func (s *TransactionService) GetAnalytics(ctx context.Context, req *models.AnalyticsRequest) (*models.AnalyticsResponse, error) {
	if _, err := time.Parse("2006-01-02", req.FromDate); err != nil {
		return nil, fmt.Errorf("invalid from_date format: %v", err)
	}
	if _, err := time.Parse("2006-01-02", req.ToDate); err != nil {
		return nil, fmt.Errorf("invalid to_date format: %v", err)
	}

	if req.Type != "" && req.Type != "income" && req.Type != "expense" {
		return nil, fmt.Errorf("invalid type filter: %s", req.Type)
	}

	if req.GroupBy != "" {
		validGroupBy := map[string]bool{
			"day": true, "week": true, "month": true, "category": true,
		}
		if !validGroupBy[req.GroupBy] {
			return nil, fmt.Errorf("invalid group_by: %s", req.GroupBy)
		}
	}

	response, err := s.repo.GetAnalytics(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get analytics: %v", err)
	}

	return response, nil
}

func (s *TransactionService) GetCategories(ctx context.Context) ([]string, error) {
	categories, err := s.repo.GetCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get categories: %v", err)
	}

	return categories, nil
}

func (s *TransactionService) ValidateTransaction(tx *models.Transaction) error {
	if tx.Amount < 0 {
		return fmt.Errorf("amount cannot be negative")
	}

	if tx.Category == "" {
		return fmt.Errorf("category is required")
	}

	if tx.Type != "income" && tx.Type != "expense" {
		return fmt.Errorf("type must be 'income' or 'expense'")
	}

	if tx.Description != "" && len(tx.Description) > 500 {
		return fmt.Errorf("description cannot exceed 500 characters")
	}

	if len(tx.Category) > 100 {
		return fmt.Errorf("category cannot exceed 100 characters")
	}

	return nil
}
