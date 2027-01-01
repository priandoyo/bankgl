# BankGL

Core Banking and General Ledger Simulation using Go, PostgreSQL and Docker.

BankGL is a small educational banking application demonstrating how
customer transactions generate double-entry accounting journals and
how those journals contribute to General Ledger balances.

## 1. Technology Stack

- Go: REST API and banking logic
- PostgreSQL: Persistent database
- Docker: Application container
- Docker Compose: Application and database orchestration
- cURL: API testing

## 2. Architecture

The application has three main functional components:

### Core Banking

Manages customer accounts and banking transactions.

- Customer management
- Balance inquiry
- Deposit
- Withdrawal
- Transfer

### Accounting Engine

Generates and validates double-entry accounting journals.

Every posted transaction must satisfy:

Total Debit = Total Credit

### General Ledger

Calculates balances from accounting journal entries.

- Cash on Hand
- Customer Deposits

## 3. Project Structure

    bankgl/
    ├── main.go
    ├── database.go
    ├── handlers.go
    ├── banking.go
    ├── accounting.go
    ├── gl.go
    ├── accounting_test.go
    ├── schema.sql
    ├── seed.sql
    ├── go.mod
    ├── go.sum
    ├── Dockerfile
    ├── docker-compose.yml
    ├── .env.example
    ├── .gitignore
    └── README.md

## 4. Database Design

The simulation uses two main tables.

### accounts

Stores both customer accounts and GL accounts.

| Account ID | Name | Type |
|---|---|---|
| GL-CASH | Cash on Hand | GL |
| GL-DEPOSITS | Customer Deposits | GL |
| C001 | Adi | CUSTOMER |
| C002 | Budi | CUSTOMER |
| C003 | Citra | CUSTOMER |

Customer accounts are linked to the Customer Deposits control account
using parent_gl_id.

### transactions

Stores individual debit and credit journal lines.

Each financial transaction has a transaction_id shared by its
journal lines.

| Field | Description |
|---|---|
| id | Journal line identifier |
| transaction_id | Financial transaction identifier |
| transaction_type | Deposit, withdrawal or transfer |
| description | Transaction description |
| account_id | Account receiving the posting |
| debit | Debit amount in IDR |
| credit | Credit amount in IDR |
| created_at | Posting timestamp |

Customer balances are calculated from journal entries. The application
does not maintain a separate customer balance column.

## 5. Accounting Rules

### Deposit

Adi deposits Rp10,000,000.

| Account | Debit | Credit |
|---|---:|---:|
| Cash on Hand | 10,000,000 | - |
| Customer Deposits - Adi | - | 10,000,000 |

### Withdrawal

Adi withdraws Rp2,000,000.

| Account | Debit | Credit |
|---|---:|---:|
| Customer Deposits - Adi | 2,000,000 | - |
| Cash on Hand | - | 2,000,000 |

### Transfer

Adi transfers Rp2,000,000 to Budi.

| Account | Debit | Credit |
|---|---:|---:|
| Customer Deposits - Adi | 2,000,000 | - |
| Customer Deposits - Budi | - | 2,000,000 |

Transfers change the customer subledger balances without changing
the total customer deposits or cash balance.

## 6. Run with Docker Compose

Requirements:

- Git
- Docker
- Docker Compose

Clone the repository:

    git clone https://github.com/priandoyo/bankgl.git
    cd bankgl

Create the environment file:

    cp .env.example .env

Start the application:

    docker compose up --build -d

Check the containers:

    docker compose ps

View application logs:

    docker compose logs -f app

The API is available at:

    http://localhost:8080

## 7. API Reference

### List Customers

    GET /customers

Example:

    curl http://localhost:8080/customers

### Check Balance

    GET /balance/{id}

Example:

    curl http://localhost:8080/balance/C001

### Deposit

    POST /deposit

Example:

    curl -X POST http://localhost:8080/deposit \
      -H "Content-Type: application/json" \
      -d '{"account_id":"C001","amount":10000000}'

### Withdrawal

    POST /withdraw

Example:

    curl -X POST http://localhost:8080/withdraw \
      -H "Content-Type: application/json" \
      -d '{"account_id":"C001","amount":2000000}'

### Transfer

    POST /transfer

Example:

    curl -X POST http://localhost:8080/transfer \
      -H "Content-Type: application/json" \
      -d '{"from_account_id":"C001","to_account_id":"C002","amount":2000000}'

### General Ledger Balances

    GET /gl/balances

Example:

    curl http://localhost:8080/gl/balances

## 8. Three-Day Banking Simulation

The workshop uses eight transactions.

### Day 1: Deposits

1. Adi deposits Rp10,000,000.
2. Budi deposits Rp5,000,000.
3. Citra deposits Rp15,000,000.

Expected result:

| Customer | Balance |
|---|---:|
| Adi | 10,000,000 |
| Budi | 5,000,000 |
| Citra | 15,000,000 |
| Total | 30,000,000 |

GL:

- Cash on Hand: Rp30,000,000
- Customer Deposits: Rp30,000,000

### Day 2: Transfers

1. Adi transfers Rp2,000,000 to Budi.
2. Budi transfers Rp1,000,000 to Citra.
3. Citra transfers Rp3,000,000 to Adi.

Expected result:

| Customer | Balance |
|---|---:|
| Adi | 11,000,000 |
| Budi | 6,000,000 |
| Citra | 13,000,000 |
| Total | 30,000,000 |

GL:

- Cash on Hand: Rp30,000,000
- Customer Deposits: Rp30,000,000

### Day 3: Withdrawals

1. Adi withdraws Rp2,000,000.
2. Citra withdraws Rp8,000,000.

Expected result:

| Customer | Balance |
|---|---:|
| Adi | 9,000,000 |
| Budi | 6,000,000 |
| Citra | 5,000,000 |
| Total | 20,000,000 |

GL:

- Cash on Hand: Rp20,000,000
- Customer Deposits: Rp20,000,000

## 9. Accounting Tests

Run the automated accounting tests:

    docker compose run --rm app sh -c "true"

For tests on a machine with Go installed:

    go test ./...

Tests validate:

- Balanced debit and credit entries
- Invalid journal entries
- Negative amounts
- Empty journals
- Zero-value journals

## 10. Data Persistence

The Go application runs in a container. PostgreSQL stores persistent
data in the Docker volume named bankgl_data.

Restarting the application does not remove customer accounts or
transaction records.

To stop the services:

    docker compose down

To stop services and permanently reset the database:

    docker compose down -v

The reset command deletes the database volume. It should only be used
when you want to start the simulation again from the initial seed data.

## 11. Important Limitations

BankGL is a simplified educational simulation, not a production
banking platform.

It does not implement:

- Authentication and authorization
- Maker-checker approval
- Interest calculation
- Loan management
- Payment network integration
- Full chart of accounts
- Period closing
- Reversal workflows
- Regulatory reporting
- Full audit and reconciliation controls

The Customer Deposits GL balance is calculated from the customer
subledger rather than independently posted to a separate control
account.

The simulation also assumes that all customer deposits are backed
by cash. It excludes bank capital, other assets, expenses and other
liabilities.

## 12. Learning Objectives

By running BankGL, participants can understand:

1. How a Core Banking API processes a transaction.
2. How banking transactions produce double-entry journals.
3. How PostgreSQL stores persistent financial records.
4. How customer subledger balances are calculated.
5. How General Ledger balances are derived.
6. How debit and credit validation supports accounting integrity.
7. How Docker Compose runs an application and its database.

---

BankGL - Core Banking and General Ledger Simulation.
