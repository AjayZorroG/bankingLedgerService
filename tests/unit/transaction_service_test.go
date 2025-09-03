package unit

import (
	"context"
	"testing"
	"time"

	"banking-api/models"
	"banking-api/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func TestTransactionService_ProcessDeposit_Success(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	account := &models.Account{
		ID:        primitive.NilObjectID,
		AccountID: "test001",
		Balance:   1000.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockPostgres.On("GetAccount", mock.Anything, "test001").Return(account, nil)
	mockPostgres.On("UpdateAccountBalance", mock.Anything, "test001", 1250.0).Return(nil)
	mockMongo.On("CreateTransaction", mock.Anything).Return(nil)

	err := service.ProcessDeposit(context.Background(), "test001", 250.0)

	assert.NoError(t, err)
	mockPostgres.AssertExpectations(t)
	mockMongo.AssertExpectations(t)
}

func TestTransactionService_ProcessDeposit_AccountNotFound(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	mockPostgres.On("GetAccount", mock.Anything, "test001").Return((*models.Account)(nil), assert.AnError)

	err := service.ProcessDeposit(context.Background(), "test001", 250.0)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "account not found")
	mockPostgres.AssertExpectations(t)
}

func TestTransactionService_ProcessDeposit_InvalidAmount(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	err := service.ProcessDeposit(context.Background(), "test001", -100.0)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "must be positive")
}

func TestTransactionService_ProcessWithdrawal_Success(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	account := &models.Account{
		ID:        primitive.NilObjectID,
		AccountID: "test001",
		Balance:   1000.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockPostgres.On("GetAccount", mock.Anything, "test001").Return(account, nil)
	mockPostgres.On("UpdateAccountBalance", mock.Anything, "test001", 750.0).Return(nil)
	mockMongo.On("CreateTransaction", mock.Anything).Return(nil)

	err := service.ProcessWithdrawal(context.Background(), "test001", 250.0)

	assert.NoError(t, err)
	mockPostgres.AssertExpectations(t)
	mockMongo.AssertExpectations(t)
}

func TestTransactionService_ProcessWithdrawal_InsufficientFunds(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	account := &models.Account{
		ID:        primitive.NilObjectID,
		AccountID: "test001",
		Balance:   100.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockPostgres.On("GetAccount", mock.Anything, "test001").Return(account, nil)

	err := service.ProcessWithdrawal(context.Background(), "test001", 250.0)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient funds")
	mockPostgres.AssertExpectations(t)
}

func TestTransactionService_GetTransactionHistory_Success(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	transactions := []models.Transaction{
		{
			AccountID:    "test001",
			Type:         "deposit",
			Amount:       100.0,
			BalanceAfter: 100.0,
			Description:  "Test deposit",
			Status:       "completed",
		},
	}

	mockPostgres.On("AccountExists", mock.Anything, "test001").Return(true, nil)
	mockMongo.On("GetTransactions", "test001").Return(transactions, nil)

	result, err := service.GetTransactionHistory("test001")

	assert.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "deposit", result[0].Type)
	mockPostgres.AssertExpectations(t)
	mockMongo.AssertExpectations(t)
}

func TestTransactionService_GetTransactionHistory_AccountNotFound(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewTransactionService(mockPostgres, mockMongo)

	mockPostgres.On("AccountExists", mock.Anything, "test001").Return(false, nil)

	result, err := service.GetTransactionHistory("test001")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "account not found")
	mockPostgres.AssertExpectations(t)
}
