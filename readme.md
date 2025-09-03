# Banking API Service

A Go-based banking ledger service with ACID compliance, asynchronous processing, and horizontal scalability.

## System Architecture

### Components

- **API Server**: Handles HTTP requests for account operations
- **Transaction Processor**: Consumes messages from Kafka and processes transactions asynchronously
- **PostgreSQL**: Stores account balances with ACID compliance
- **MongoDB**: Stores transaction logs for scalability and query efficiency
- **Kafka**: Message broker for asynchronous transaction processing
- **Docker**: Containerization for all services

### Project Structure

.
├── cmd/
│ ├── api/ # API server entry point
│ └── processor/ # Transaction processor entry point
├── config/ # Configuration management
├── database/ # Database abstractions
├── handlers/ # HTTP request handlers
├── messaging/ # Kafka messaging
├── models/ # Data models
├── services/ # Business logic
├── tests/ # Test suites
└── scripts/ # DB initialization

### Data Flow

1. Client → API Server (HTTP)
2. API Server → Kafka (messages)
3. Kafka → Transaction Processor (async)
4. Transaction Processor → PostgreSQL (balances)
5. Transaction Processor → MongoDB (logs)

## Quick Start

1. **Install Rancher Desktop**  
   Download and install Rancher Desktop.

2. **Download the Project**  
   Click the green “Code” button on GitHub, then “Download ZIP”.  
   Unzip the folder on your computer.

3. **Set Script Permissions**  
   Make the startup script executable by running:

   chmod +x scripts/wait-for-it.sh

   This is important for the services to start properly.

4. **Open a Terminal**  
   On Mac, open the “Terminal” app.  
   On Windows, open “Command Prompt” or “PowerShell”.
5. **Go to the Project Folder**  
   Type this in your terminal and press Enter:

   cd path/to/your/project-folder

   (Replace `path/to/your/project-folder` with the folder you unzipped.)

6. **Start Everything**  
   Type this and press Enter:

   docker-compose up -d --build --scale processor=3

   This will start all the parts of the project.

7. **Wait for Services**  
   The services need about 1-2 minutes to initialize properly.
   You can monitor the startup process with:

   docker-compose logs -f

   Wait until you see all services are ready.

   Note: The startup time is primarily due to Kafka's initialization process:

   - Kafka needs to wait for Zookeeper to be fully operational
   - It requires time to initialize and verify its log directories
   - Leader election process needs to complete
   - Default topics need to be created and configured

   While this may seem long, it ensures a stable and reliable messaging system.

8. **Check if It's Working**  
   Type this and press Enter:

   docker-compose ps

   If you see lots of "Running", you did it!

9. **Try the API**  
   Open your web browser and go to:

   http://localhost:8080/health

   If you see “OK”, everything is ready!

## Features

- ✅ ACID-compliant transactions
- ✅ Async processing with Kafka
- ✅ Horizontal scaling
- ✅ Comprehensive test suite
- ✅ Docker containerization
- ✅ Health monitoring

### Setup Options

## Option 1: Docker Compose (Recommended)

### Prerequisites

1. Install Docker and Docker Compose
2. Make sure ports 8080, 5432, 27017, and 9092 are available

### Setup Steps

1. Clone the repository
2. Make the wait-for-it script executable:

   chmod +x scripts/wait-for-it.sh

3. Start all services:

   docker-compose up -d --build --scale processor=3

4. Initialize databases (first time only):

   # Wait for services to be ready

   docker-compose logs -f

   # Initialize PostgreSQL

   docker-compose exec postgres psql -U bankinguser -d banking -f /scripts/init-postgres.sql

   # Initialize MongoDB

   docker-compose exec mongodb mongosh -u bankinguser -p bankingpass --file /scripts/init-mongo.js

5. Verify services:

   # Check service status

   docker-compose ps

   # Test API health

   curl http://localhost:8080/health

### Troubleshooting Docker Setup

- If services fail to start:

  docker-compose down -v # Clean up everything
  docker-compose up -d --build # Rebuild and start

- Check logs for specific services:

  docker-compose logs api
  docker-compose logs processor

## Option 2: Local Development

### Prerequisites

1. Go 1.23+
2. PostgreSQL
3. MongoDB
4. Kafka & Zookeeper
5. Make (optional)

### Setup Steps

1. Install Local Dependencies (macOS example with Homebrew):

   brew install postgresql mongodb-community kafka
   brew services start postgresql
   brew services start mongodb-community
   brew services start kafka

2. Initialize Databases:

   # PostgreSQL

   createdb banking
   createuser -P bankinguser # Set password to 'bankingpass'
   psql -U bankinguser -d banking -f scripts/init-postgres.sql

   # MongoDB

   mongosh --eval "db.getSiblingDB('admin').createUser({user:'bankinguser',pwd:'bankingpass',roles:[{role:'readWrite',db:'banking'}]})"
   mongosh -u bankinguser -p bankingpass banking scripts/init-mongo.js

3. Set Environment Variables:

   export DB_POSTGRES_DSN="postgres://bankinguser:bankingpass@localhost:5432/banking"
   export DB_MONGO_URI="mongodb://bankinguser:bankingpass@localhost:27017/banking"
   export KAFKA_BROKERS="localhost:9092"
   export KAFKA_TOPIC="banking-transactions"
   export KAFKA_CONSUMER_GROUP="transaction-processor"
   export SERVER_PORT="8080"
   export ENVIRONMENT="development"

4. Run Services (in separate terminals):

   # Terminal 1 - API Server

   cd cmd/api && go run main.go

   # Terminal 2 - Transaction Processor

   cd cmd/processor && go run main.go

5. Verify Setup:

   # Check API health

   curl http://localhost:8080/health

   # Create test account

   curl -X POST http://localhost:8080/accounts \
    -H "Content-Type: application/json" \
    -d '{"account_id": "test1", "initial_balance": 1000.00}'

### Troubleshooting Local Setup

- Verify each service is running:

  # PostgreSQL

  psql -U bankinguser -d banking -c "SELECT 1"

  # MongoDB

  mongosh -u bankinguser -p bankingpass --eval "db.runCommand({ping: 1})"

  # Kafka

  kafka-topics --list --bootstrap-server localhost:9092

- Check service logs:

  tail -f /usr/local/var/log/mongodb/mongo.log
  tail -f /usr/local/var/log/postgres.log
  tail -f /usr/local/var/log/kafka/kafka.log

# Connection Details

## Default Connection Strings

- PostgreSQL: `postgres://bankinguser:bankingpass@postgres:5432/banking`
- MongoDB: `mongodb://bankinguser:bankingpass@mongodb:27017/banking`
- Kafka: `kafka:9092`

These defaults are configured for containerized deployment. For local development, override them using environment variables as shown above.

# Prerequisites

- Docker and Docker Compose (for containerized deployment)
- Go 1.23+ (for local development)
- Make (optional, but recommended)

# Running with Docker Compose

# Clone the repository

git clone <repository-url>
cd banking-api

# Start all services

make docker-up

# Or directly with docker-compose

docker-compose up -d --build --scale processor=3

# Check running services

docker-compose ps

# View logs

docker-compose logs -f

## Access Points

### Container Environment

- **API Server**: http://localhost:8080
- **PostgreSQL**: postgres:5432
- **MongoDB**: mongodb:27017
- **Kafka**: kafka:9092

### Local Development

- **API Server**: http://localhost:8080
- **PostgreSQL**: localhost:5432
- **MongoDB**: localhost:27017
- **Kafka**: localhost:9092

## Development

## First Time Setup

1. Install dependencies:

   go mod download

2. Set up Git configuration (one-time setup):

   git config core.fileMode true

   This ensures script permissions are tracked correctly.

# Build both binaries

make build

# Build API server only

make build-api

# Build processor only

make build-processor

# Run API server locally

make run-api

# Run processor locally

make run-processor

## Environment Variables

### Container Environment (Default)

DB_POSTGRES_DSN=postgres://bankinguser:bankingpass@postgres:5432/banking
DB_MONGO_URI=mongodb://bankinguser:bankingpass@mongodb:27017/banking
KAFKA_BROKERS=kafka:9092
KAFKA_TOPIC=banking-transactions
KAFKA_CONSUMER_GROUP=transaction-processor
SERVER_PORT=8080
ENVIRONMENT=production

### Local Development

DB_POSTGRES_DSN=postgres://bankinguser:bankingpass@localhost:5432/banking
DB_MONGO_URI=mongodb://bankinguser:bankingpass@localhost:27017/banking
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=banking-transactions
KAFKA_CONSUMER_GROUP=transaction-processor
SERVER_PORT=8080
ENVIRONMENT=development

## API Endpoints

### Health Check

# Check Service Health

curl -X GET http://localhost:8080/health

### Account Operations

#### Create Account

# Create a new account

curl -X POST http://localhost:8080/accounts \
 -H "Content-Type: application/json" \
 -d '{
"account_id": "acc001",
"initial_balance": 1000.00
}'

#### Get Account Details

# Get account information

curl -X GET http://localhost:8080/accounts/acc001

#### Get Account Transactions

# Get transaction history

curl -X GET http://localhost:8080/accounts/acc001/transactions

### Transaction Operations

#### Deposit Funds

# Deposit money into account

curl -X POST http://localhost:8080/accounts/deposit \
 -H "Content-Type: application/json" \
 -d '{
"account_id":"acc001",
"amount": 500.00
}'

#### Withdraw Funds

# Withdraw money from account

curl -X POST http://localhost:8080/accounts/withdraw \
 -H "Content-Type: application/json" \
 -d '{
"account_id":"acc001",
"amount": 300.00
}'

# Testing

# Running Tests

# Run all tests

make test

# Run unit tests only

go test ./tests/unit/... -v

# Run integration tests

go test ./tests/integration/... -v

# Run feature tests

go test ./tests/feature/... -v

# Run specific test file

go test ./tests/unit/account_service_test.go -v

# Run with coverage

go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out

# Test Structure

- **Unit Tests**: `tests/unit/` - Isolated component testing
- **Integration Tests**: `tests/integration/` - Service integration testing
- **Feature Tests**: `tests/feature/` - End-to-end workflow testing

# Configuration

# Database Configuration

- **PostgreSQL**: ACID-compliant relational database for account balances
- **MongoDB**: NoSQL database for scalable transaction logging
- **Connection pooling**: Optimized for high concurrency

# Kafka Configuration

- **Topic**: `banking-transactions`
- **Consumer Group**: `transaction-processor`
- **Message Format**: JSON serialized TransactionMessage
- **Partitioning**: By account_id for ordering guarantees

# Scale processor instances

docker-compose up -d --scale processor=5

# Environment variables for tuning

WORKER_COUNT=10 # Number of concurrent processors
KAFKA_CONSUMER_GROUP=tx-processor-group-1

# Performance Considerations

# Horizontal Scaling

# Scale API instances

docker-compose up -d --scale api=3 --scale processor=5

# Load balancer configuration (example with nginx)

# Add nginx service to docker-compose for load balancing

# Database Optimization

- PostgreSQL: Indexes on account_id and timestamps
- MongoDB: Compound indexes for transaction queries
- Connection pooling for both databases

# Kafka Optimization

- Message batching and compression
- Consumer group rebalancing
- Dead letter queue for failed messages

## Troubleshooting

### Common Issues

1. **Service Startup**: Wait 30-40s for initialization (primarily for Kafka setup)
2. **Port Conflicts**: Check ports 8080, 5432, 27017, 9092
3. **Database Connection**: Verify with `docker-compose logs -f`

### Debugging

# View logs

docker-compose logs -f [service]

# Check health

curl http://localhost:8080/health

# Reset environment

docker-compose down -v && docker-compose up -d

# Monitoring & Metrics

# Health Checks

# API health

curl http://localhost:8080/health

# Database health (manual check)

docker-compose exec postgres pg_isready
docker-compose exec mongodb mongosh --eval "db.adminCommand('ping')"

# Logging

- Structured JSON logging in production
- Debug logging in development
- Correlation IDs for request tracing

# Future Enhancements

- [ ] Redis caching for frequent account queries
- [ ] Prometheus metrics endpoint
- [ ] Grafana dashboards for monitoring
- [ ] OpenAPI/Swagger documentation
- [ ] JWT authentication
- [ ] Rate limiting
- [ ] Circuit breakers for external services
- [ ] Distributed tracing with Jaeger

# Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

# Support

For issues related to this implementation, please check:

1. Docker and Docker Compose documentation
2. Go documentation for version 1.23+
3. PostgreSQL and MongoDB official documentation
4. Apache Kafka documentation
