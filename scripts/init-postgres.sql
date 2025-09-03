-- Create test database if it doesn't exist
SELECT 'CREATE DATABASE testdb' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'testdb')\gexec

-- Create banking database if it doesn't exist
SELECT 'CREATE DATABASE banking' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'banking')\gexec

-- Create test user with proper permissions
CREATE USER testuser WITH PASSWORD 'testpass';
GRANT ALL PRIVILEGES ON DATABASE testdb TO testuser;

-- Switch to testdb and set up schema
\c testdb;

-- Create accounts table in testdb
CREATE TABLE accounts (
    id SERIAL PRIMARY KEY,
    account_id VARCHAR(50) UNIQUE NOT NULL,
    balance DECIMAL(15, 2) NOT NULL CHECK (balance >= 0),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Grant permissions to testuser
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO testuser;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO testuser;

-- Connect to banking database
\c banking;

-- Create accounts table
CREATE TABLE accounts (
    id SERIAL PRIMARY KEY,
    account_id VARCHAR(50) UNIQUE NOT NULL,
    balance DECIMAL(15, 2) NOT NULL CHECK (balance >= 0),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL
);

-- Create indexes
CREATE INDEX idx_accounts_account_id ON accounts(account_id);
CREATE INDEX idx_accounts_created_at ON accounts(created_at);

-- Insert sample data (optional)
INSERT INTO accounts (account_id, balance, created_at, updated_at)
VALUES 
    ('sample001', 1000.00, NOW(), NOW()),
    ('sample002', 500.00, NOW(), NOW());