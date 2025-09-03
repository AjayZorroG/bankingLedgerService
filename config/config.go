package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	PostgresDSN   string
	MongoDBURI    string
	KafkaBrokers  []string
	ServerPort    string
	Environment   string
	WorkerCount   int
	KafkaTopic    string
	ConsumerGroup string
}

func LoadConfig() *Config {
	brokers := getEnv("KAFKA_BROKERS", "kafka:9092")

	return &Config{
		PostgresDSN:   getEnv("DB_POSTGRES_DSN", "postgres://bankinguser:bankingpass@postgres:5432/banking"),
		MongoDBURI:    getEnv("DB_MONGO_URI", "mongodb://bankinguser:bankingpass@mongodb:27017/banking"),
		KafkaBrokers:  strings.Split(brokers, ","),
		ServerPort:    getEnv("SERVER_PORT", "8080"),
		Environment:   getEnv("ENVIRONMENT", "development"),
		WorkerCount:   getEnvAsInt("WORKER_COUNT", 5),
		KafkaTopic:    getEnv("KAFKA_TOPIC", "banking-transactions"),
		ConsumerGroup: getEnv("KAFKA_CONSUMER_GROUP", "transaction-processor"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
