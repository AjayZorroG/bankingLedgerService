package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"banking-api/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresDB struct {
	Pool *pgxpool.Pool
}

func NewPostgresDB(connectionString string) (*PostgresDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	config, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf("unable to parse connection string: %v", err)
	}

	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnLifetime = time.Hour
	config.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %v", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %v", err)
	}

	log.Println("Connected to PostgreSQL successfully")
	return &PostgresDB{Pool: pool}, nil
}

func (db *PostgresDB) Close() {
	db.Pool.Close()
}

func (db *PostgresDB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

func (db *PostgresDB) CreateAccount(ctx context.Context, account *models.Account) error {
	query := `
        INSERT INTO accounts (account_id, balance, created_at, updated_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `

	_, err := db.Pool.Exec(ctx, query,
		account.AccountID,
		account.Balance,
		account.CreatedAt,
		account.UpdatedAt,
	)
	return err
}

func (db *PostgresDB) GetAccount(ctx context.Context, accountID string) (*models.Account, error) {
	query := `
        SELECT account_id, balance, created_at, updated_at
        FROM accounts 
        WHERE account_id = $1
    `

	var account models.Account
	err := db.Pool.QueryRow(ctx, query, accountID).Scan(
		&account.AccountID,
		&account.Balance,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &account, nil
}

func (db *PostgresDB) UpdateAccountBalance(ctx context.Context, accountID string, newBalance float64) error {
	query := `
        UPDATE accounts 
        SET balance = $1, updated_at = $2
        WHERE account_id = $3
    `

	_, err := db.Pool.Exec(ctx, query, newBalance, time.Now(), accountID)
	return err
}

func (db *PostgresDB) AccountExists(ctx context.Context, accountID string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = $1)`
	var exists bool
	err := db.Pool.QueryRow(ctx, query, accountID).Scan(&exists)
	return exists, err
}
