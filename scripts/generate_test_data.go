package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/wb-go/wbf/dbpg"

	"base/models"
	"base/repositories"
)

func main() {
	dsn := getDSN()
	if dsn == "" {
		log.Fatal("Database connection string not provided")
	}

	_, err := dbpg.New(dsn, []string{dsn}, &dbpg.Options{
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	repo := repositories.NewTransactionRepository()

	ctx := context.Background()
	err = generateTestData(ctx, repo)
	if err != nil {
		log.Fatalf("Failed to generate test data: %v", err)
	}

	fmt.Println("Test data generated successfully!")
}

func getDSN() string {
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

func generateTestData(ctx context.Context, repo *repositories.TransactionRepository) error {
	_ = []string{
		"Income", "Salary", "Freelance", "Investment", "Bonus",
		"Food", "Transportation", "Entertainment", "Shopping", "Utilities",
		"Healthcare", "Education", "Travel", "Insurance", "Rent",
	}

	transactionTypes := []string{"income", "expense"}

	incomeDescriptions := []string{
		"Monthly salary", "Freelance project", "Investment dividend", "Year-end bonus",
		"Side hustle", "Consulting fee", "Royalty payment", "Stock sale",
	}

	expenseDescriptions := []string{
		"Grocery shopping", "Gas station", "Restaurant dinner", "Movie tickets",
		"Online shopping", "Electricity bill", "Internet bill", "Phone bill",
		"Doctor visit", "Gym membership", "Coffee", "Public transport",
		"Hotel booking", "Flight ticket", "Car insurance", "Rent payment",
	}

	startDate := time.Now().AddDate(0, -6, 0)
	endDate := time.Now()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < 1000; i++ {
		daysDiff := int(endDate.Sub(startDate).Hours() / 24)
		randomDays := rand.Intn(daysDiff)
		transactionDate := startDate.AddDate(0, 0, randomDays)

		transactionType := transactionTypes[rand.Intn(len(transactionTypes))]

		var category string
		if transactionType == "income" {
			incomeCategories := []string{"Income", "Salary", "Freelance", "Investment", "Bonus"}
			category = incomeCategories[rand.Intn(len(incomeCategories))]
		} else {
			expenseCategories := []string{"Food", "Transportation", "Entertainment", "Shopping", "Utilities", "Healthcare", "Education", "Travel", "Insurance", "Rent"}
			category = expenseCategories[rand.Intn(len(expenseCategories))]
		}

		var amount float64
		var description string

		if transactionType == "income" {
			amount = float64(rand.Intn(9000) + 1000)
			description = incomeDescriptions[rand.Intn(len(incomeDescriptions))]
		} else {
			amount = float64(rand.Intn(495) + 5)
			description = expenseDescriptions[rand.Intn(len(expenseDescriptions))]
		}

		amount += float64(rand.Intn(100)) / 100.0

		transaction := &models.Transaction{
			ID:          uuid.New(),
			Amount:      amount,
			Description: description,
			Category:    category,
			Type:        transactionType,
			Date:        transactionDate,
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}

		err := repo.Create(ctx, transaction)
		if err != nil {
			return fmt.Errorf("failed to create transaction %d: %w", i+1, err)
		}

		if (i+1)%100 == 0 {
			fmt.Printf("Generated %d transactions...\n", i+1)
		}
	}

	return nil
}
