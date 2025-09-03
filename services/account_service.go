package services

import (
	"context"
	"fmt"
	"time"

	"banking-api/database"
	"banking-api/models"
)

type AccountService struct {
	postgresDB database.AccountRepository
	mongoDB    database.TransactionRepository
}

func NewAccountService(postgresDB database.AccountRepository, mongoDB database.TransactionRepository) *AccountService {
	return &AccountService{
		postgresDB: postgresDB,
		mongoDB:    mongoDB,
	}
}

func (s *AccountService) CreateAccount(ctx context.Context, req *models.CreateAccountRequest) (*models.AccountResponse, error) {
	// Check if account already exists
	exists, err := s.postgresDB.AccountExists(ctx, req.AccountID)
	if err != nil {
		return nil, fmt.Errorf("error checking account existence: %v", err)
	}
	if exists {
		return nil, fmt.Errorf("account with ID %s already exists", req.AccountID)
	}

	if req.InitialBalance < 0 {
		return nil, fmt.Errorf("initial balance cannot be negative")
	}

	now := time.Now()
	account := &models.Account{
		AccountID: req.AccountID,
		Balance:   req.InitialBalance,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Create account in PostgreSQL
	if err := s.postgresDB.CreateAccount(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to create account: %v", err)
	}

	// Create account in MongoDB for transaction history
	if err := s.mongoDB.CreateAccount(account); err != nil {
		// We might want to rollback the PostgreSQL creation here
		return nil, fmt.Errorf("failed to create account in ledger: %v", err)
	}

	return &models.AccountResponse{
		ID:        account.ID.Hex(),
		AccountID: account.AccountID,
		Balance:   account.Balance,
		CreatedAt: account.CreatedAt,
	}, nil
}

func (s *AccountService) GetAccount(ctx context.Context, accountID string) (*models.AccountResponse, error) {
	account, err := s.postgresDB.GetAccount(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("account not found: %v", err)
	}

	return &models.AccountResponse{
		ID:        account.ID.Hex(),
		AccountID: account.AccountID,
		Balance:   account.Balance,
		CreatedAt: account.CreatedAt,
	}, nil
}

func (s *AccountService) AccountExists(ctx context.Context, accountID string) (bool, error) {
	return s.postgresDB.AccountExists(ctx, accountID)
}
