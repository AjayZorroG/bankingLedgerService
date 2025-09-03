package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"banking-api/config"
	"banking-api/database"
	"banking-api/messaging"
	"banking-api/models"
	"banking-api/services"
)

func main() {
	log.Println("Starting Transaction Processor...")

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize databases
	postgresDB, err := database.NewPostgresDB(cfg.PostgresDSN)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}
	defer postgresDB.Close()

	mongoDB, err := database.ConnectMongoDB(cfg.MongoDBURI, "banking")
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongoDB.Client.Disconnect(context.Background())

	// Initialize Kafka consumer
	kafkaConsumer := messaging.NewKafkaConsumer(cfg)
	defer kafkaConsumer.Close()

	// Initialize transaction service
	transactionService := services.NewTransactionService(postgresDB, mongoDB)

	// Create context with cancellation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Printf("Received signal: %v, shutting down...", sig)
		cancel()
	}()

	// Start consuming messages
	log.Printf("Starting to consume transactions from topic: %s", cfg.KafkaTopic)

	err = kafkaConsumer.ConsumeTransactions(ctx, func(message *models.TransactionMessage) error {
		log.Printf("Processing transaction message: %+v", message)

		// Process based on transaction type
		switch message.Type {
		case "deposit":
			err := transactionService.ProcessDeposit(ctx, message.AccountID, message.Amount)
			if err != nil {
				log.Printf("Failed to process deposit: %v", err)
				return err
			}
			log.Printf("Successfully processed deposit for account: %s, amount: %.2f",
				message.AccountID, message.Amount)

		case "withdrawal":
			err := transactionService.ProcessWithdrawal(ctx, message.AccountID, message.Amount)
			if err != nil {
				log.Printf("Failed to process withdrawal: %v", err)
				return err
			}
			log.Printf("Successfully processed withdrawal for account: %s, amount: %.2f",
				message.AccountID, message.Amount)

		default:
			log.Printf("Unknown transaction type: %s", message.Type)
			return nil // Skip unknown types
		}

		return nil
	})

	if err != nil && err != context.Canceled {
		log.Fatal("Error in consumer:", err)
	}

	log.Println("Transaction processor stopped gracefully")
}
