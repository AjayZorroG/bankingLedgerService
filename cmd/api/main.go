package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"banking-api/config"
	"banking-api/database"
	"banking-api/handlers"
	"banking-api/messaging"

	"github.com/gorilla/mux"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Connect to PostgreSQL
	postgresDB, err := database.NewPostgresDB(cfg.PostgresDSN)
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}
	defer postgresDB.Close()

	// Connect to MongoDB
	mongoDB, err := database.ConnectMongoDB(cfg.MongoDBURI, "banking")
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}
	defer mongoDB.Client.Disconnect(context.Background())

	// Initialize Kafka producer
	kafkaProducer := messaging.NewKafkaProducer(cfg)
	defer kafkaProducer.Close()

	// Initialize handlers
	accountHandler := handlers.NewAccountHandler(postgresDB, mongoDB, kafkaProducer, cfg)

	// Setup router
	router := mux.NewRouter()

	// Root endpoint
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Banking API Server is running.."))
	}).Methods("GET")

	// API routes
	router.HandleFunc("/health", accountHandler.HealthCheck).Methods("GET")
	router.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	router.HandleFunc("/accounts/{account_id}", accountHandler.GetAccount).Methods("GET")
	router.HandleFunc("/accounts/deposit", accountHandler.Deposit).Methods("POST")
	router.HandleFunc("/accounts/withdraw", accountHandler.Withdraw).Methods("POST")
	router.HandleFunc("/accounts/{account_id}/transactions", accountHandler.GetTransactions).Methods("GET")

	// Start server
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on :%s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited properly")
}
