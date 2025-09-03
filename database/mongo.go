package database

import (
	"context"
	"log"
	"time"

	"banking-api/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDB struct {
	Client          *mongo.Client
	AccountColl     *mongo.Collection
	TransactionColl *mongo.Collection
	DatabaseName    string
}

func ConnectMongoDB(connectionString, dbName string) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().ApplyURI(connectionString)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	db := client.Database(dbName)

	log.Println("Connected to MongoDB successfully")
	return &MongoDB{
		Client:          client,
		AccountColl:     db.Collection("accounts"),
		TransactionColl: db.Collection("transactions"),
		DatabaseName:    dbName,
	}, nil
}

func (m *MongoDB) CreateAccount(account *models.Account) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	account.ID = primitive.NilObjectID
	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()

	result, err := m.AccountColl.InsertOne(ctx, account)
	if err != nil {
		return err
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		account.ID = oid
	}

	transaction := models.Transaction{
		AccountID:       account.AccountID,
		Type:            "initial",
		Amount:          account.Balance,
		BalanceAfter:    account.Balance,
		Description:     "Initial account creation",
		TransactionDate: time.Now(),
		Status:          "completed",
	}

	_, err = m.TransactionColl.InsertOne(ctx, transaction)
	return err
}

func (m *MongoDB) GetAccount(accountID string) (*models.Account, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var account models.Account
	err := m.AccountColl.FindOne(ctx, bson.M{"account_id": accountID}).Decode(&account)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (m *MongoDB) CreateTransaction(transaction *models.Transaction) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	transaction.ID = primitive.NilObjectID
	transaction.TransactionDate = time.Now()

	_, err := m.TransactionColl.InsertOne(ctx, transaction)
	return err
}

func (m *MongoDB) GetTransactions(accountID string) ([]models.Transaction, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var transactions []models.Transaction
	cursor, err := m.TransactionColl.Find(ctx, bson.M{"account_id": accountID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	for cursor.Next(ctx) {
		var transaction models.Transaction
		if err := cursor.Decode(&transaction); err != nil {
			return nil, err
		}
		transactions = append(transactions, transaction)
	}

	return transactions, nil
}

func (m *MongoDB) AccountExists(accountID string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := m.AccountColl.CountDocuments(ctx, bson.M{"account_id": accountID})
	return count > 0, err
}
