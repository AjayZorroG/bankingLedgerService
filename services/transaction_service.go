package services

import (
	"context"
	"fmt"
	"time"

	"banking-api/database"
	"banking-api/models"
)

type TransactionService struct {
	postgresDB database.AccountRepository
	mongoDB    database.TransactionRepository
}

func NewTransactionService(postgresDB database.AccountRepository, mongoDB database.TransactionRepository) *TransactionService {
	return &TransactionService{
		postgresDB: postgresDB,
		mongoDB:    mongoDB,
	}
}

func (s *TransactionService) ProcessDeposit(ctx context.Context, accountID string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}

	account, err := s.postgresDB.GetAccount(ctx, accountID)
	if err != nil {
		return fmt.Errorf("account not found: %v", err)
	}

	newBalance := account.Balance + amount

	// Update balance in PostgreSQL
	if err := s.postgresDB.UpdateAccountBalance(ctx, accountID, newBalance); err != nil {
		return fmt.Errorf("failed to update balance: %v", err)
	}

	// Record transaction in MongoDB
	transaction := &models.Transaction{
		AccountID:       accountID,
		Type:            "deposit",
		Amount:          amount,
		BalanceAfter:    newBalance,
		Description:     fmt.Sprintf("Deposit of %.2f", amount),
		TransactionDate: time.Now(),
		Status:          "completed",
	}

	if err := s.mongoDB.CreateTransaction(transaction); err != nil {
		return fmt.Errorf("failed to record transaction: %v", err)
	}

	return nil
}

func (s *TransactionService) ProcessWithdrawal(ctx context.Context, accountID string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}

	account, err := s.postgresDB.GetAccount(ctx, accountID)
	if err != nil {
		return fmt.Errorf("account not found: %v", err)
	}

	if account.Balance < amount {
		return fmt.Errorf("insufficient funds")
	}

	newBalance := account.Balance - amount

	// Update balance in PostgreSQL
	if err := s.postgresDB.UpdateAccountBalance(ctx, accountID, newBalance); err != nil {
		return fmt.Errorf("failed to update balance: %v", err)
	}

	// Record transaction in MongoDB
	transaction := &models.Transaction{
		AccountID:       accountID,
		Type:            "withdrawal",
		Amount:          amount,
		BalanceAfter:    newBalance,
		Description:     fmt.Sprintf("Withdrawal of %.2f", amount),
		TransactionDate: time.Now(),
		Status:          "completed",
	}

	if err := s.mongoDB.CreateTransaction(transaction); err != nil {
		return fmt.Errorf("failed to record transaction: %v", err)
	}

	return nil
}

func (s *TransactionService) GetTransactionHistory(accountID string) ([]models.Transaction, error) {
	exists, err := s.postgresDB.AccountExists(context.Background(), accountID)
	if err != nil || !exists {
		return nil, fmt.Errorf("account not found")
	}

	return s.mongoDB.GetTransactions(accountID)
}
