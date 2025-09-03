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

type MockPostgresDB struct {
	mock.Mock
}

func (m *MockPostgresDB) CreateAccount(ctx context.Context, account *models.Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockPostgresDB) GetAccount(ctx context.Context, accountID string) (*models.Account, error) {
	args := m.Called(ctx, accountID)
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockPostgresDB) UpdateAccountBalance(ctx context.Context, accountID string, newBalance float64) error {
	args := m.Called(ctx, accountID, newBalance)
	return args.Error(0)
}

func (m *MockPostgresDB) AccountExists(ctx context.Context, accountID string) (bool, error) {
	args := m.Called(ctx, accountID)
	return args.Bool(0), args.Error(1)
}

func (m *MockPostgresDB) Ping(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

func (m *MockPostgresDB) Close() {
	m.Called()
}

type MockMongoDB struct {
	mock.Mock
}

func (m *MockMongoDB) CreateAccount(account *models.Account) error {
	args := m.Called(account)
	return args.Error(0)
}

func (m *MockMongoDB) GetAccount(accountID string) (*models.Account, error) {
	args := m.Called(accountID)
	return args.Get(0).(*models.Account), args.Error(1)
}

func (m *MockMongoDB) CreateTransaction(transaction *models.Transaction) error {
	args := m.Called(transaction)
	return args.Error(0)
}

func (m *MockMongoDB) GetTransactions(accountID string) ([]models.Transaction, error) {
	args := m.Called(accountID)
	return args.Get(0).([]models.Transaction), args.Error(1)
}

func (m *MockMongoDB) AccountExists(accountID string) (bool, error) {
	args := m.Called(accountID)
	return args.Bool(0), args.Error(1)
}

func TestAccountService_CreateAccount_Success(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewAccountService(mockPostgres, mockMongo)

	req := &models.CreateAccountRequest{
		AccountID:      "test001",
		InitialBalance: 1000.0,
	}

	mockPostgres.On("AccountExists", mock.Anything, "test001").Return(false, nil)
	mockPostgres.On("CreateAccount", mock.Anything, mock.Anything).Return(nil)
	mockMongo.On("CreateAccount", mock.Anything).Return(nil)

	result, err := service.CreateAccount(context.Background(), req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test001", result.AccountID)
	assert.Equal(t, 1000.0, result.Balance)

	mockPostgres.AssertExpectations(t)
	mockMongo.AssertExpectations(t)
}

func TestAccountService_CreateAccount_AlreadyExists(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewAccountService(mockPostgres, mockMongo)

	req := &models.CreateAccountRequest{
		AccountID:      "test001",
		InitialBalance: 1000.0,
	}

	mockPostgres.On("AccountExists", mock.Anything, "test001").Return(true, nil)

	result, err := service.CreateAccount(context.Background(), req)

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "already exists")

	mockPostgres.AssertExpectations(t)
}

func TestAccountService_GetAccount_Success(t *testing.T) {
	mockPostgres := new(MockPostgresDB)
	mockMongo := new(MockMongoDB)

	service := services.NewAccountService(mockPostgres, mockMongo)

	expectedAccount := &models.Account{
		ID:        primitive.NilObjectID,
		AccountID: "test001",
		Balance:   1000.0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockPostgres.On("GetAccount", mock.Anything, "test001").Return(expectedAccount, nil)

	result, err := service.GetAccount(context.Background(), "test001")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test001", result.AccountID)
	assert.Equal(t, 1000.0, result.Balance)

	mockPostgres.AssertExpectations(t)
}
