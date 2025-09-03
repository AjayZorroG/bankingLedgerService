package feature

import (
	"bytes"
	"context"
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

func TestBankingFlow_Feature(t *testing.T) {
	// Setup
	cfg := config.LoadConfig()

	postgresDB, err := database.NewPostgresDB("postgres://testuser:testpass@postgres:5432/testdb")
	if err != nil {
		t.Skipf("Skipping feature test: %v", err)
	}
	defer postgresDB.Close()

	mongoDB, err := database.ConnectMongoDB("mongodb://testuser:testpass@mongodb:27017/testdb", "testdb")
	if err != nil {
		t.Skipf("Skipping feature test: %v", err)
	}
	defer mongoDB.Client.Disconnect(context.Background())

	kafkaProducer := messaging.NewKafkaProducer(cfg)
	handler := handlers.NewAccountHandler(postgresDB, mongoDB, kafkaProducer, cfg)

	router := mux.NewRouter()
	router.HandleFunc("/accounts", handler.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{account_id}", handler.GetAccount).Methods("GET")
	router.HandleFunc("/accounts/deposit", handler.Deposit).Methods("POST")
	router.HandleFunc("/accounts/withdraw", handler.Withdraw).Methods("POST")
	router.HandleFunc("/accounts/{account_id}/transactions", handler.GetTransactions).Methods("GET")

	server := httptest.NewServer(router)
	defer server.Close()

	client := &http.Client{Timeout: 10 * time.Second}

	t.Run("Complete banking flow", func(t *testing.T) {
		// 1. Create account
		createReq := models.CreateAccountRequest{
			AccountID:      "feature-test-001",
			InitialBalance: 1000.0,
		}

		jsonData, _ := json.Marshal(createReq)
		req, _ := http.NewRequest("POST", server.URL+"/accounts", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		var account models.AccountResponse
		err = json.NewDecoder(resp.Body).Decode(&account)
		assert.NoError(t, err)
		assert.Equal(t, "feature-test-001", account.AccountID)
		assert.Equal(t, 1000.0, account.Balance)

		// 2. Get account to verify creation
		getReq, _ := http.NewRequest("GET", server.URL+"/accounts/feature-test-001", nil)
		getResp, err := client.Do(getReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, getResp.StatusCode)

		var retrievedAccount models.AccountResponse
		err = json.NewDecoder(getResp.Body).Decode(&retrievedAccount)
		assert.NoError(t, err)
		assert.Equal(t, 1000.0, retrievedAccount.Balance)

		// 3. Make a deposit (async via Kafka)
		depositReq := models.TransactionRequest{
			AccountID: "feature-test-001",
			Amount:    500.0,
			Type:      "deposit",
		}

		depositData, _ := json.Marshal(depositReq)
		depositHttpReq, _ := http.NewRequest("POST", server.URL+"/accounts/deposit", bytes.NewBuffer(depositData))
		depositHttpReq.Header.Set("Content-Type", "application/json")

		depositResp, err := client.Do(depositHttpReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, depositResp.StatusCode)

		// 4. Make a withdrawal (async via Kafka)
		withdrawalReq := models.TransactionRequest{
			AccountID: "feature-test-001",
			Amount:    300.0,
			Type:      "withdrawal",
		}

		withdrawalData, _ := json.Marshal(withdrawalReq)
		withdrawalHttpReq, _ := http.NewRequest("POST", server.URL+"/accounts/withdraw", bytes.NewBuffer(withdrawalData))
		withdrawalHttpReq.Header.Set("Content-Type", "application/json")

		withdrawalResp, err := client.Do(withdrawalHttpReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusAccepted, withdrawalResp.StatusCode)

		// 5. Get transaction history
		// Note: In a real scenario, we'd wait for async processing to complete
		time.Sleep(2 * time.Second) // Brief wait for async processing

		historyReq, _ := http.NewRequest("GET", server.URL+"/accounts/feature-test-001/transactions", nil)
		historyResp, err := client.Do(historyReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, historyResp.StatusCode)

		var transactions []models.Transaction
		err = json.NewDecoder(historyResp.Body).Decode(&transactions)
		assert.NoError(t, err)
		assert.True(t, len(transactions) >= 1) // At least initial transaction

		// Verify transaction types
		var foundInitial, foundDeposit, foundWithdrawal bool
		for _, tx := range transactions {
			switch tx.Type {
			case "initial":
				foundInitial = true
			case "deposit":
				foundDeposit = true
			case "withdrawal":
				foundWithdrawal = true
			}
		}

		assert.True(t, foundInitial, "Should have initial transaction")
		assert.True(t, foundDeposit, "Should have deposit transaction")
		assert.True(t, foundWithdrawal, "Should have withdrawal transaction")

	})

	t.Run("Error scenarios", func(t *testing.T) {
		// Test duplicate account creation
		duplicateReq := models.CreateAccountRequest{
			AccountID:      "feature-test-001", // Already exists
			InitialBalance: 500.0,
		}

		jsonData, _ := json.Marshal(duplicateReq)
		req, _ := http.NewRequest("POST", server.URL+"/accounts", bytes.NewBuffer(jsonData))
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

		// Test negative amount
		negativeReq := models.TransactionRequest{
			AccountID: "feature-test-001",
			Amount:    -100.0,
			Type:      "deposit",
		}

		negativeData, _ := json.Marshal(negativeReq)
		negativeHttpReq, _ := http.NewRequest("POST", server.URL+"/accounts/deposit", bytes.NewBuffer(negativeData))
		negativeHttpReq.Header.Set("Content-Type", "application/json")

		negativeResp, err := client.Do(negativeHttpReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, negativeResp.StatusCode)

		// Test non-existent account
		nonExistentReq, _ := http.NewRequest("GET", server.URL+"/accounts/non-existent-account", nil)
		nonExistentResp, err := client.Do(nonExistentReq)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, nonExistentResp.StatusCode)
	})
}
