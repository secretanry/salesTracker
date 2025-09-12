package testutils

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	"base/models"
)

type TestDB struct {
	DB   *dbpg.DB
	conn *sql.DB
}

func SetupTestDB(t *testing.T) *TestDB {
	testDSN := getTestDSN()

	wbfDB, err := dbpg.New(testDSN, []string{testDSN}, &dbpg.Options{
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		t.Fatalf("Failed to create test database connection: %v", err)
	}

	conn := wbfDB.Master

	return &TestDB{
		DB:   wbfDB,
		conn: conn,
	}
}

func (tdb *TestDB) CleanupTestDB(t *testing.T) {
	if tdb.conn != nil {
		_, err := tdb.conn.Exec("DELETE FROM transactions")
		if err != nil {
			t.Logf("Warning: Failed to clean up test data: %v", err)
		}

		err = tdb.conn.Close()
		if err != nil {
			t.Logf("Warning: Failed to close test database connection: %v", err)
		}
	}
}

func getTestDSN() string {
	host := getEnv("TEST_DB_HOST", "localhost")
	port := getEnv("TEST_DB_PORT", "5432")
	user := getEnv("TEST_DB_USER", "postgres")
	pass := getEnv("TEST_DB_PASS", "postgres")
	name := getEnv("TEST_DB_NAME", "salestracker_test")
	sslMode := getEnv("TEST_DB_SSL_MODE", "disable")

	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s timezone=UTC",
		host, user, pass, name, port, sslMode)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func CreateTestTransaction(t *testing.T, tdb *TestDB) *models.Transaction {
	tx := &models.Transaction{
		ID:          uuid.New(),
		Amount:      100.50,
		Description: "Test transaction",
		Category:    "Test Category",
		Type:        "income",
		Date:        time.Now().UTC(),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	query := `
		INSERT INTO transactions (id, amount, description, category, type, date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := tdb.DB.Master.ExecContext(context.Background(), query,
		tx.ID, tx.Amount, tx.Description, tx.Category, tx.Type, tx.Date, tx.CreatedAt, tx.UpdatedAt)
	if err != nil {
		t.Fatalf("Failed to create test transaction: %v", err)
	}

	return tx
}

func CreateTestTransactions(t *testing.T, tdb *TestDB, count int) []*models.Transaction {
	transactions := make([]*models.Transaction, count)

	for i := 0; i < count; i++ {
		tx := &models.Transaction{
			ID:          uuid.New(),
			Amount:      float64(100 + i*10),
			Description: fmt.Sprintf("Test transaction %d", i+1),
			Category:    fmt.Sprintf("Category %d", (i%3)+1),
			Type:        []string{"income", "expense"}[i%2],
			Date:        time.Now().UTC().AddDate(0, 0, -i),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}

		query := `
			INSERT INTO transactions (id, amount, description, category, type, date, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		`

		_, err := tdb.DB.Master.ExecContext(context.Background(), query,
			tx.ID, tx.Amount, tx.Description, tx.Category, tx.Type, tx.Date, tx.CreatedAt, tx.UpdatedAt)
		if err != nil {
			t.Fatalf("Failed to create test transaction %d: %v", i+1, err)
		}

		transactions[i] = tx
	}

	return transactions
}

func AssertTransactionEqual(t *testing.T, expected, actual *models.Transaction) {
	if expected.ID != actual.ID {
		t.Errorf("Expected ID %s, got %s", expected.ID, actual.ID)
	}
	if expected.Amount != actual.Amount {
		t.Errorf("Expected Amount %f, got %f", expected.Amount, actual.Amount)
	}
	if expected.Description != actual.Description {
		t.Errorf("Expected Description %s, got %s", expected.Description, actual.Description)
	}
	if expected.Category != actual.Category {
		t.Errorf("Expected Category %s, got %s", expected.Category, actual.Category)
	}
	if expected.Type != actual.Type {
		t.Errorf("Expected Type %s, got %s", expected.Type, actual.Type)
	}
	if !expected.Date.Equal(actual.Date) {
		t.Errorf("Expected Date %v, got %v", expected.Date, actual.Date)
	}
}

func AssertAnalyticsEqual(t *testing.T, expected, actual *models.AnalyticsSummary) {
	if expected.TotalAmount != actual.TotalAmount {
		t.Errorf("Expected TotalAmount %f, got %f", expected.TotalAmount, actual.TotalAmount)
	}
	if expected.AverageAmount != actual.AverageAmount {
		t.Errorf("Expected AverageAmount %f, got %f", expected.AverageAmount, actual.AverageAmount)
	}
	if expected.Count != actual.Count {
		t.Errorf("Expected Count %d, got %d", expected.Count, actual.Count)
	}
	if expected.MedianAmount != actual.MedianAmount {
		t.Errorf("Expected MedianAmount %f, got %f", expected.MedianAmount, actual.MedianAmount)
	}
	if expected.Percentile90 != actual.Percentile90 {
		t.Errorf("Expected Percentile90 %f, got %f", expected.Percentile90, actual.Percentile90)
	}
	if expected.IncomeTotal != actual.IncomeTotal {
		t.Errorf("Expected IncomeTotal %f, got %f", expected.IncomeTotal, actual.IncomeTotal)
	}
	if expected.ExpenseTotal != actual.ExpenseTotal {
		t.Errorf("Expected ExpenseTotal %f, got %f", expected.ExpenseTotal, actual.ExpenseTotal)
	}
	if expected.NetAmount != actual.NetAmount {
		t.Errorf("Expected NetAmount %f, got %f", expected.NetAmount, actual.NetAmount)
	}
}

type MockTimeProvider struct {
	FixedTime time.Time
}

func (m *MockTimeProvider) Now() time.Time {
	return m.FixedTime
}

func SetMockTime(t time.Time) *MockTimeProvider {
	return &MockTimeProvider{FixedTime: t}
}
