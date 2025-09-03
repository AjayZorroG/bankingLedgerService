// Create admin user
db.createUser({
    user: "bankinguser",
    pwd: "bankingpass",
    roles: ["readWrite", "dbAdmin"]
});

// Create test user and give it access to testdb
db = db.getSiblingDB('testdb');
db.createUser({
    user: "testuser",
    pwd: "testpass",
    roles: [
        { role: "readWrite", db: "testdb" },
        { role: "dbAdmin", db: "testdb" }
    ]
});

// Switch to the banking database
db = db.getSiblingDB('banking');

// Create collections with validation
db.createCollection("accounts", {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            required: ["account_id", "balance", "created_at"],
            properties: {
                account_id: {
                    bsonType: "string",
                    description: "must be a string and is required"
                },
                balance: {
                    bsonType: "double",
                    minimum: 0,
                    description: "must be a non-negative double and is required"
                },
                created_at: {
                    bsonType: "date",
                    description: "must be a date and is required"
                }
            }
        }
    }
});

// Create collections with validation
db.createCollection("transactions", {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            required: ["account_id"],
            properties: {
                account_id: {
                    bsonType: "string",
                    description: "must be a string and is required"
                },
                type: {
                    bsonType: "string",
                    description: "must be a string and is required"
                },
                amount: {
                    bsonType: "double",
                    minimum: 0,
                    description: "must be a non-negative double and is required"
                },
                balance_after: {
                    bsonType: "double",
                    description: "must be a double and is required"
                },
                description: {
                    bsonType: "string",
                    description: "must be a string"
                },
                transaction_date: {
                    bsonType: "date",
                    description: "must be a date and is required"
                },
                status: {
                    bsonType: "string",
                    description: "must be a string and is required"
                }
            }
        }
    }
});

// Create indexes
db.accounts.createIndex({ "account_id": 1 }, { unique: true });
db.transactions.createIndex({ "account_id": 1 });
db.transactions.createIndex({ "transaction_date": -1 });
db.transactions.createIndex({ "status": 1 });