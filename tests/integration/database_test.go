package integration

import (
	"context"
	"testing"
	"time"

	"banking-api/database"
	"banking-api/models"

	"github.com/stretchr/testify/assert"
)

func TestPostgresDB_Integration(t *testing.T) {
	db, err := database.NewPostgresDB("postgres://testuser:testpass@postgres:5432/testdb")
	if err != nil {
		t.Skipf("Skipping PostgreSQL integration test: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// Test connection
	err = db.Ping(ctx)
	assert.NoError(t, err)

	// Test account creation
	account := &models.Account{
		AccountID: "db-test-001",
		Balance:   1000.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = db.CreateAccount(ctx, account)
	assert.NoError(t, err)

	// Test account retrieval
	retrieved, err := db.GetAccount(ctx, "db-test-001")
	assert.NoError(t, err)
	assert.Equal(t, "db-test-001", retrieved.AccountID)
	assert.Equal(t, 1000.0, retrieved.Balance)

	// Test account exists
	exists, err := db.AccountExists(ctx, "db-test-001")
	assert.NoError(t, err)
	assert.True(t, exists)

	// Test update balance
	err = db.UpdateAccountBalance(ctx, "db-test-001", 1500.0)
	assert.NoError(t, err)

	updated, err := db.GetAccount(ctx, "db-test-001")
	assert.NoError(t, err)
	assert.Equal(t, 1500.0, updated.Balance)
}

func TestMongoDB_Integration(t *testing.T) {
	mongoDB, err := database.ConnectMongoDB("mongodb://testuser:testpass@mongodb:27017/testdb", "testdb")
	if err != nil {
		t.Skipf("Skipping MongoDB integration test: %v", err)
	}
	defer mongoDB.Client.Disconnect(context.Background())

	// Test account creation
	account := &models.Account{
		AccountID: "mongo-test-001",
		Balance:   2000.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = mongoDB.CreateAccount(account)
	assert.NoError(t, err)

	// Test account retrieval
	retrieved, err := mongoDB.GetAccount("mongo-test-001")
	assert.NoError(t, err)
	assert.Equal(t, "mongo-test-001", retrieved.AccountID)
	assert.Equal(t, 2000.0, retrieved.Balance)

	// Test transaction creation
	transaction := &models.Transaction{
		AccountID:       "mongo-test-001",
		Type:            "deposit",
		Amount:          500.0,
		BalanceAfter:    2500.0,
		Description:     "Integration test deposit",
		TransactionDate: time.Now(),
		Status:          "completed",
	}

	err = mongoDB.CreateTransaction(transaction)
	assert.NoError(t, err)

	// Test transaction retrieval
	transactions, err := mongoDB.GetTransactions("mongo-test-001")
	assert.NoError(t, err)
	assert.Len(t, transactions, 1) // Only the deposit transaction
	assert.Equal(t, "deposit", transactions[0].Type)
}
