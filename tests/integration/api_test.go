package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"banking-api/config"
	"banking-api/database"
	"banking-api/handlers"
	"banking-api/messaging"
	"banking-api/models"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
)

func setupTestServer() (*httptest.Server, *database.PostgresDB, *database.MongoDB, error) {
	cfg := config.LoadConfig()

	// Use test databases
	postgresDB, err := database.NewPostgresDB("postgres://testuser:testpass@postgres:5432/testdb")
	if err != nil {
		return nil, nil, nil, err
	}

	mongoDB, err := database.ConnectMongoDB("mongodb://testuser:testpass@mongodb:27017/testdb", "testdb")
	if err != nil {
		return nil, nil, nil, err
	}

	// Mock Kafka producer for testing
	kafkaProducer := messaging.NewKafkaProducer(cfg)

	handler := handlers.NewAccountHandler(postgresDB, mongoDB, kafkaProducer, cfg)

	router := mux.NewRouter()
	router.HandleFunc("/accounts", handler.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{account_id}", handler.GetAccount).Methods("GET")
	router.HandleFunc("/accounts/deposit", handler.Deposit).Methods("POST")
	router.HandleFunc("/accounts/withdraw", handler.Withdraw).Methods("POST")
	router.HandleFunc("/accounts/{account_id}/transactions", handler.GetTransactions).Methods("GET")
	router.HandleFunc("/health", handler.HealthCheck).Methods("GET")

	server := httptest.NewServer(router)
	return server, postgresDB, mongoDB, nil
}

func TestAPI_CreateAccount_Integration(t *testing.T) {
	server, postgresDB, mongoDB, err := setupTestServer()
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}
	defer server.Close()
	defer postgresDB.Close()
	defer mongoDB.Client.Disconnect(nil)

	// Test data
	createReq := models.CreateAccountRequest{
		AccountID:      "int-test-001",
		InitialBalance: 1000.0,
	}

	jsonData, _ := json.Marshal(createReq)
	req, _ := http.NewRequest("POST", server.URL+"/accounts", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var account models.AccountResponse
	err = json.NewDecoder(resp.Body).Decode(&account)
	assert.NoError(t, err)
	assert.Equal(t, "int-test-001", account.AccountID)
	assert.Equal(t, 1000.0, account.Balance)
}

func TestAPI_GetAccount_Integration(t *testing.T) {
	server, postgresDB, mongoDB, err := setupTestServer()
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}
	defer server.Close()
	defer postgresDB.Close()
	defer mongoDB.Client.Disconnect(nil)

	// First create an account
	createReq := models.CreateAccountRequest{
		AccountID:      "int-test-002",
		InitialBalance: 500.0,
	}

	jsonData, _ := json.Marshal(createReq)
	req, _ := http.NewRequest("POST", server.URL+"/accounts", bytes.NewBuffer(jsonData))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// Then get the account
	getReq, _ := http.NewRequest("GET", server.URL+"/accounts/int-test-002", nil)
	getResp, err := client.Do(getReq)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, getResp.StatusCode)

	var account models.AccountResponse
	err = json.NewDecoder(getResp.Body).Decode(&account)
	assert.NoError(t, err)
	assert.Equal(t, "int-test-002", account.AccountID)
	assert.Equal(t, 500.0, account.Balance)
}

func TestAPI_HealthCheck_Integration(t *testing.T) {
	server, postgresDB, mongoDB, err := setupTestServer()
	if err != nil {
		t.Skipf("Skipping integration test: %v", err)
	}
	defer server.Close()
	defer postgresDB.Close()
	defer mongoDB.Client.Disconnect(nil)

	req, _ := http.NewRequest("GET", server.URL+"/health", nil)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}
