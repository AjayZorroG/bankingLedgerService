package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Account struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	AccountID string             `json:"account_id" bson:"account_id"`
	Balance   float64            `json:"balance" bson:"balance"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time          `json:"updated_at" bson:"updated_at"`
}

type Transaction struct {
	ID              primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	AccountID       string             `json:"account_id" bson:"account_id"`
	Type            string             `json:"type" bson:"type"`
	Amount          float64            `json:"amount" bson:"amount"`
	BalanceAfter    float64            `json:"balance_after" bson:"balance_after"`
	Description     string             `json:"description" bson:"description"`
	TransactionDate time.Time          `json:"transaction_date" bson:"transaction_date"`
	Status          string             `json:"status" bson:"status"`
}

type CreateAccountRequest struct {
	AccountID      string  `json:"account_id"`
	InitialBalance float64 `json:"initial_balance"`
}

type TransactionRequest struct {
	AccountID string  `json:"account_id"`
	Amount    float64 `json:"amount"`
	Type      string  `json:"type,omitempty"`
}

type TransactionMessage struct {
	RequestID string    `json:"request_id"`
	AccountID string    `json:"account_id"`
	Type      string    `json:"type"`
	Amount    float64   `json:"amount"`
	Timestamp time.Time `json:"timestamp"`
}

type AccountResponse struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Balance   float64   `json:"balance"`
	CreatedAt time.Time `json:"created_at"`
}
