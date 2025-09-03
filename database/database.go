package database

import (
	"banking-api/models"
	"context"
)

type Database interface {
	Ping(ctx context.Context) error
	Close()
}

type AccountRepository interface {
	CreateAccount(ctx context.Context, account *models.Account) error
	GetAccount(ctx context.Context, accountID string) (*models.Account, error)
	UpdateAccountBalance(ctx context.Context, accountID string, newBalance float64) error
	AccountExists(ctx context.Context, accountID string) (bool, error)
}

type TransactionRepository interface {
	CreateTransaction(transaction *models.Transaction) error
	CreateAccount(account *models.Account) error
	GetTransactions(accountID string) ([]models.Transaction, error)
}
