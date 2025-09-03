package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"banking-api/config"
	"banking-api/database"
	"banking-api/messaging"
	"banking-api/models"
	"banking-api/services"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

type AccountHandler struct {
	PostgresDB     *database.PostgresDB
	MongoDB        *database.MongoDB
	KafkaProducer  *messaging.KafkaProducer
	AccountService *services.AccountService
	Config         *config.Config
}

func NewAccountHandler(postgresDB *database.PostgresDB, mongoDB *database.MongoDB, kafkaProducer *messaging.KafkaProducer, cfg *config.Config) *AccountHandler {
	accountService := services.NewAccountService(postgresDB, mongoDB)
	return &AccountHandler{
		PostgresDB:     postgresDB,
		MongoDB:        mongoDB,
		KafkaProducer:  kafkaProducer,
		AccountService: accountService,
		Config:         cfg,
	}
}

func (h *AccountHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	// Check database connections
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.PostgresDB.Ping(ctx); err != nil {
		http.Error(w, "PostgreSQL connection failed", http.StatusServiceUnavailable)
		return
	}

	if err := h.MongoDB.Client.Ping(ctx, nil); err != nil {
		http.Error(w, "MongoDB connection failed", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "OK",
		"postgres": "connected",
		"mongodb":  "connected",
	})
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req models.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.InitialBalance < 0 {
		http.Error(w, "Initial balance cannot be negative", http.StatusBadRequest)
		return
	}

	account, err := h.AccountService.CreateAccount(r.Context(), &req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(account)
}

func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Amount must be positive", http.StatusBadRequest)
		return
	}

	// Create transaction message for Kafka
	transactionMsg := &models.TransactionMessage{
		RequestID: uuid.New().String(),
		AccountID: req.AccountID,
		Type:      "deposit",
		Amount:    req.Amount,
		Timestamp: time.Now(),
	}

	if err := h.KafkaProducer.ProduceTransaction(r.Context(), transactionMsg); err != nil {
		http.Error(w, "Failed to process transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"message":    "Transaction accepted for processing",
		"status":     "processing",
		"request_id": transactionMsg.RequestID,
	})
}

func (h *AccountHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Amount <= 0 {
		http.Error(w, "Amount must be positive", http.StatusBadRequest)
		return
	}

	// Create transaction message for Kafka
	transactionMsg := &models.TransactionMessage{
		RequestID: uuid.New().String(),
		AccountID: req.AccountID,
		Type:      "withdrawal",
		Amount:    req.Amount,
		Timestamp: time.Now(),
	}

	if err := h.KafkaProducer.ProduceTransaction(r.Context(), transactionMsg); err != nil {
		http.Error(w, "Failed to process transaction", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"message":    "Transaction accepted for processing",
		"status":     "processing",
		"request_id": transactionMsg.RequestID,
	})
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	account, err := h.AccountService.GetAccount(r.Context(), accountID)
	if err != nil {
		http.Error(w, "Account not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

func (h *AccountHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["account_id"]

	transactions, err := h.MongoDB.GetTransactions(accountID)
	if err != nil {
		http.Error(w, "Error retrieving transactions", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(transactions)
}
