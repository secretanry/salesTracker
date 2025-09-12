package repositories

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	"base/models"
	"base/modules/pg"
)

type TransactionRepository struct {
	db *dbpg.DB
}

func NewTransactionRepository() *TransactionRepository {
	return &TransactionRepository{
		db: pg.GetWBF(),
	}
}

func (r *TransactionRepository) Create(ctx context.Context, tx *models.Transaction) error {
	query := `
		INSERT INTO transactions (id, amount, description, category, type, date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	now := time.Now()
	_, err := r.db.Master.ExecContext(ctx, query,
		tx.ID, tx.Amount, tx.Description, tx.Category, tx.Type, tx.Date, now, now)

	return err
}

func (r *TransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Transaction, error) {
	query := `
		SELECT id, amount, description, category, type, date, created_at, updated_at
		FROM transactions
		WHERE id = $1
	`

	var tx models.Transaction
	err := r.db.Master.QueryRowContext(ctx, query, id).Scan(
		&tx.ID, &tx.Amount, &tx.Description, &tx.Category, &tx.Type, &tx.Date, &tx.CreatedAt, &tx.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, err
	}

	return &tx, nil
}

func (r *TransactionRepository) Update(ctx context.Context, tx *models.Transaction) error {
	query := `
		UPDATE transactions
		SET amount = $2, description = $3, category = $4, type = $5, date = $6, updated_at = $7
		WHERE id = $1
	`

	_, err := r.db.Master.ExecContext(ctx, query,
		tx.ID, tx.Amount, tx.Description, tx.Category, tx.Type, tx.Date, time.Now())

	return err
}

func (r *TransactionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM transactions WHERE id = $1`
	_, err := r.db.Master.ExecContext(ctx, query, id)
	return err
}

func (r *TransactionRepository) List(ctx context.Context, req *models.TransactionListRequest) (*models.TransactionListResponse, error) {
	whereClause, args := r.buildWhereClause(req)

	orderClause := r.buildOrderClause(req)

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM transactions %s", whereClause)
	var total int64
	err := r.db.Master.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	offset := (req.Page - 1) * req.PageSize
	totalPages := int((total + int64(req.PageSize) - 1) / int64(req.PageSize))

	query := fmt.Sprintf(`
		SELECT id, amount, description, category, type, date, created_at, updated_at
		FROM transactions
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderClause, len(args)+1, len(args)+2)

	args = append(args, req.PageSize, offset)

	rows, err := r.db.Master.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var tx models.Transaction
		err := rows.Scan(&tx.ID, &tx.Amount, &tx.Description, &tx.Category, &tx.Type, &tx.Date, &tx.CreatedAt, &tx.UpdatedAt)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}

	return &models.TransactionListResponse{
		Transactions: transactions,
		Total:        total,
		Page:         req.Page,
		PageSize:     req.PageSize,
		TotalPages:   totalPages,
	}, nil
}

func (r *TransactionRepository) GetAnalytics(ctx context.Context, req *models.AnalyticsRequest) (*models.AnalyticsResponse, error) {
	fromDate, err := time.Parse("2006-01-02", req.FromDate)
	if err != nil {
		return nil, fmt.Errorf("invalid from_date format: %v", err)
	}

	toDate, err := time.Parse("2006-01-02", req.ToDate)
	if err != nil {
		return nil, fmt.Errorf("invalid to_date format: %v", err)
	}

	toDate = toDate.Add(23*time.Hour + 59*time.Minute + 59*time.Second)

	whereClause, args := r.buildAnalyticsWhereClause(req, fromDate, toDate)

	summary, err := r.getAnalyticsSummary(ctx, whereClause, args)
	if err != nil {
		return nil, err
	}

	var data []models.AnalyticsData
	if req.GroupBy != "" {
		data, err = r.getAnalyticsData(ctx, req, whereClause, args)
		if err != nil {
			return nil, err
		}
	}

	return &models.AnalyticsResponse{
		Summary: *summary,
		Data:    data,
	}, nil
}

func (r *TransactionRepository) buildWhereClause(req *models.TransactionListRequest) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	if req.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, req.Category)
		argIndex++
	}

	if req.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, req.Type)
		argIndex++
	}

	if req.FromDate != "" {
		conditions = append(conditions, fmt.Sprintf("date >= $%d", argIndex))
		args = append(args, req.FromDate)
		argIndex++
	}

	if req.ToDate != "" {
		conditions = append(conditions, fmt.Sprintf("date <= $%d", argIndex))
		args = append(args, req.ToDate)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	return whereClause, args
}

func (r *TransactionRepository) buildOrderClause(req *models.TransactionListRequest) string {
	sortBy := req.SortBy
	if sortBy == "" {
		sortBy = "date"
	}

	sortDir := req.SortDir
	if sortDir == "" {
		sortDir = "desc"
	}

	return fmt.Sprintf("ORDER BY %s %s", sortBy, strings.ToUpper(sortDir))
}

func (r *TransactionRepository) buildAnalyticsWhereClause(req *models.AnalyticsRequest, fromDate, toDate time.Time) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argIndex := 1

	conditions = append(conditions, fmt.Sprintf("date >= $%d", argIndex))
	args = append(args, fromDate)
	argIndex++

	conditions = append(conditions, fmt.Sprintf("date <= $%d", argIndex))
	args = append(args, toDate)
	argIndex++

	if req.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, req.Category)
		argIndex++
	}

	if req.Type != "" {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, req.Type)
		argIndex++
	}

	return "WHERE " + strings.Join(conditions, " AND "), args
}

func (r *TransactionRepository) getAnalyticsSummary(ctx context.Context, whereClause string, args []interface{}) (*models.AnalyticsSummary, error) {
	query := fmt.Sprintf(`
		SELECT 
			COALESCE(SUM(amount), 0) as total_amount,
			COALESCE(AVG(amount), 0) as average_amount,
			COUNT(*) as count,
			COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median_amount,
			COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90,
			COALESCE(MIN(amount), 0) as min_amount,
			COALESCE(MAX(amount), 0) as max_amount,
			COALESCE(SUM(CASE WHEN type = 'income' THEN amount ELSE 0 END), 0) as income_total,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) as expense_total
		FROM transactions
		%s
	`, whereClause)

	var summary models.AnalyticsSummary
	err := r.db.Master.QueryRowContext(ctx, query, args...).Scan(
		&summary.TotalAmount, &summary.AverageAmount, &summary.Count,
		&summary.MedianAmount, &summary.Percentile90, &summary.MinAmount, &summary.MaxAmount,
		&summary.IncomeTotal, &summary.ExpenseTotal,
	)
	if err != nil {
		return nil, err
	}

	summary.NetAmount = summary.IncomeTotal - summary.ExpenseTotal

	return &summary, nil
}

func (r *TransactionRepository) getAnalyticsData(ctx context.Context, req *models.AnalyticsRequest, whereClause string, args []interface{}) ([]models.AnalyticsData, error) {
	var groupByClause string
	var selectClause string

	switch req.GroupBy {
	case "day":
		groupByClause = "DATE(date)"
		selectClause = "DATE(date) as period"
	case "week":
		groupByClause = "DATE_TRUNC('week', date)"
		selectClause = "DATE_TRUNC('week', date) as period"
	case "month":
		groupByClause = "DATE_TRUNC('month', date)"
		selectClause = "DATE_TRUNC('month', date) as period"
	case "category":
		groupByClause = "category"
		selectClause = "category as period"
	default:
		return nil, fmt.Errorf("invalid group_by value: %s", req.GroupBy)
	}

	query := fmt.Sprintf(`
		SELECT 
			%s,
			COALESCE(SUM(amount), 0) as amount,
			COUNT(*) as count,
			COALESCE(AVG(amount), 0) as average,
			COALESCE(PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY amount), 0) as median,
			COALESCE(PERCENTILE_CONT(0.9) WITHIN GROUP (ORDER BY amount), 0) as percentile_90
		FROM transactions
		%s
		GROUP BY %s
		ORDER BY %s
	`, selectClause, whereClause, groupByClause, groupByClause)

	rows, err := r.db.Master.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []models.AnalyticsData
	for rows.Next() {
		var item models.AnalyticsData
		err := rows.Scan(
			&item.Period, &item.Amount, &item.Count, &item.Average, &item.Median, &item.Percentile90,
		)
		if err != nil {
			return nil, err
		}
		data = append(data, item)
	}

	return data, nil
}

func (r *TransactionRepository) GetCategories(ctx context.Context) ([]string, error) {
	query := `SELECT DISTINCT category FROM transactions ORDER BY category`

	rows, err := r.db.Master.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var category string
		err := rows.Scan(&category)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	return categories, nil
}
