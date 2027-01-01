# BankGL — Core Banking and General Ledger Simulation

A hands-on banking application built with Go, PostgreSQL and Docker Compose.

**Workshop duration:** Approximately 45 minutes  
**Environment:** Google Cloud Shell  
**Repository:** https://github.com/priandoyo/bankgl

---

## 1. Workshop Overview

BankGL is a simplified Core Banking and General Ledger simulation designed to demonstrate how customer banking transactions generate accounting journals and contribute to General Ledger balances.

Participants will learn how a banking transaction moves through several layers:

1. Core Banking processes customer transactions.
2. The Accounting Engine generates double-entry journal entries.
3. PostgreSQL stores the accounting records.
4. The General Ledger calculates account balances.
5. Accounting reconciliation verifies debit and credit equality.

### Learning Objectives

By the end of this workshop, participants should understand:

- How a simple Core Banking API works.
- How deposits, withdrawals and transfers are processed.
- How double-entry accounting is implemented in software.
- How customer subledger balances are calculated.
- How General Ledger balances are derived.
- How SQL can inspect and validate accounting records.
- How Go applications run inside Docker containers.
- How PostgreSQL provides persistent data storage.
- How to manage source code using Git and GitHub.

## 2. Technology Stack

| Technology | Purpose |
|---|---|
| Go | Application programming language |
| PostgreSQL 16 | Relational database |
| Docker | Application containerization |
| Docker Compose | Container orchestration |
| Git | Source code version control |
| GitHub | Source code repository |
| Google Cloud Shell | Cloud-based development environment |
| cURL | API testing |
| SQL | Database inspection and reconciliation |

### Architecture

```text
                 Users / API Clients
                         |
                         | HTTP / JSON
                         |
                  Core Banking API
                     (Go :8080)
                         |
             +-----------+-----------+
             |                       |
       Banking Logic          Accounting Engine
             |                       |
             |                Double-entry Journals
             |                       |
             +-----------+-----------+
                         |
                    PostgreSQL
                       :5432
                         |
              +----------+----------+
              |                     |
        Customer Accounts      Journal Entries
        (Subledger)                  |
                                    |
                             General Ledger
                                    |
                             GL Reconciliation
```

### Main Components

**Core Banking**

Responsible for customer banking operations:

- Customer management
- Balance inquiry
- Deposit
- Withdrawal
- Transfer

**Accounting Engine**

Responsible for generating and validating double-entry journals.

Every posted transaction must satisfy:

`Total Debit = Total Credit`

**General Ledger**

Calculates account balances from accounting journal entries.

The simulation includes:

- Cash on Hand
- Customer Deposits

## 3. Project Structure

```text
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
```

### Important Files

| File | Description |
|---|---|
| main.go | Application entry point |
| database.go | PostgreSQL connection |
| handlers.go | HTTP API handlers |
| banking.go | Banking transaction logic |
| accounting.go | Journal validation and posting |
| gl.go | General Ledger calculations |
| accounting_test.go | Automated accounting tests |
| schema.sql | Database table definitions |
| seed.sql | Initial accounts and customer data |
| go.mod | Go module and dependencies |
| go.sum | Dependency checksums |
| Dockerfile | Go application container build |
| docker-compose.yml | Application and database services |

## 4. Step 1 — Open Google Cloud Shell

Open:

https://shell.cloud.google.com/

Wait until the terminal is ready.

Check the installed tools:

```bash
go version
git --version
docker --version
docker compose version
```

The workshop uses Go 1.23 as its project compatibility requirement. A newer Go version can also be used.

## 5. Step 2 — Clone the GitHub Repository

Clone BankGL:

```bash
git clone https://github.com/priandoyo/bankgl.git
```

Enter the project directory:

```bash
cd bankgl
```

Inspect the files:

```bash
ls -la
```

The repository contains the Go application, SQL scripts, Docker configuration and documentation.

## 6. Step 3 — Configure GitHub Authentication

During the workshop preparation, GitHub authentication was required to publish code changes from Google Cloud Shell.

This section documents the important lessons.

### 6.1 Configure Git Author Identity

Git needs a name and email address to identify the author of a commit.

Configure the name:

```bash
git config --global user.name "Anjar Priandoyo"
```

Configure the email:

```bash
git config --global user.email "YOUR_GITHUB_EMAIL"
```

Use the email address associated with your GitHub account.

**Important distinction:**

- `git config user.name` identifies the commit author.
- `git config user.email` identifies the commit author's email.
- Neither command authenticates you with GitHub.

### 6.2 Authenticate with GitHub CLI

Google Cloud Shell has GitHub CLI available.

Check:

```bash
gh --version
```

Start authentication:

```bash
gh auth login
```

Follow the interactive prompts:

1. Select GitHub.com.
2. Select Login with a web browser.
3. Select HTTPS if asked for the Git protocol.
4. Copy the one-time authentication code displayed in Cloud Shell.
5. Open the URL displayed by GitHub CLI, normally:

   https://github.com/login/device

6. Enter the one-time code.
7. Approve the GitHub authorization request.

Return to Cloud Shell.

Verify authentication:

```bash
gh auth status
```

### 6.3 Connect Git to GitHub CLI

Run:

```bash
gh auth setup-git
```

This configures Git to use GitHub CLI authentication.

### 6.4 Commit and Push Changes

Check the modified files:

```bash
git status
```

Stage the files:

```bash
git add banking.go go.mod go.sum
```

Create a commit:

```bash
git commit -m "Fix build and add Go dependency checksums"
```

Push to GitHub:

```bash
git push origin main
```

### GitHub Authentication Lessons

GitHub no longer supports using an ordinary account password for Git operations over HTTPS.

If authentication fails:

- Do not use your Gmail password as the GitHub password.
- Use GitHub CLI browser authentication or a supported Personal Access Token.
- A GitHub username is different from the email used for Git commits.
- Never share authentication tokens or device codes.

In this workshop, GitHub CLI browser authentication was the preferred solution.

## 7. Step 4 — Generate Go Dependency Checksums

Inspect the Go module:

```bash
cat go.mod
```

Generate dependency information:

```bash
go mod tidy
```

This command:

- Downloads required Go dependencies.
- Resolves module requirements.
- Updates `go.mod` when necessary.
- Generates `go.sum`.

Inspect the generated files:

```bash
ls -l go.mod go.sum
```

Display checksums:

```bash
cat go.sum
```

### Understanding go.mod and go.sum

**go.mod**

Defines the Go module and its dependency requirements.

Example:

```go
module github.com/priandoyo/bankgl

go 1.23

require github.com/jackc/pgx/v5 v5.7.2
```

It also contains indirect dependencies.

**go.sum**

Contains cryptographic checksums used by Go to verify downloaded module content.

It is not a list of application source code. It is dependency verification information.

Do not manually invent checksum values. Generate them using:

```bash
go mod tidy
```

Both `go.mod` and `go.sum` should be committed to GitHub.

## 8. Step 5 — Run Accounting Tests

Run:

```bash
go test ./...
```

Expected successful result:

```text
ok github.com/priandoyo/bankgl
```

The automated tests validate:

- Balanced debit and credit entries.
- Invalid journal entries.
- Negative amounts.
- Empty journals.
- Zero-value journals.

### Compilation Issue Encountered

During the workshop preparation, the original `banking.go` contained an invalid reference:

```go
// Avoid unused imports if this file is edited during the workshop.
var _ = pgxpool.ErrClosed
```

This caused:

```text
./banking.go:306:17: undefined: pgxpool.ErrClosed
```

The unnecessary reference was removed using:

```bash
sed -i '/Avoid unused imports if this file is edited during the workshop/d; /var _ = pgxpool.ErrClosed/d' banking.go
```

The `pgxpool` import was retained because it is required by the `Bank` structure.

Run the tests again:

```bash
go test ./...
```

The tests passed successfully.

## 9. Step 6 — Compile the Application

Run:

```bash
go build ./...
```

If the command returns to the terminal without errors, the Go application has compiled successfully.

This verifies compilation before container deployment.

## 10. Step 7 — Build and Start Docker Compose

Start the application:

```bash
docker compose up --build -d
```

This command:

1. Builds the Go application image.
2. Downloads PostgreSQL 16 if necessary.
3. Creates the PostgreSQL container.
4. Initializes the database using `schema.sql`.
5. Loads initial data using `seed.sql`.
6. Starts the BankGL application.
7. Creates persistent PostgreSQL storage.

Check the containers:

```bash
docker compose ps
```

Expected services:

| Container | Service | Port |
|---|---|---:|
| bankgl-app | Go application | 8080 |
| bankgl-db | PostgreSQL | 5432 |

PostgreSQL should show a healthy status.

View application logs:

```bash
docker compose logs -f app
```

## 11. Step 8 — Test the Initial Customer Data

Test the customer API:

```bash
curl http://localhost:8080/customers
```

Expected result:

```json
[
  {
    "account_id": "C001",
    "name": "Adi",
    "balance": 0
  },
  {
    "account_id": "C002",
    "name": "Budi",
    "balance": 0
  },
  {
    "account_id": "C003",
    "name": "Citra",
    "balance": 0
  }
]
```

The initial database contains three customers:

| Account ID | Customer |
|---|---|
| C001 | Adi |
| C002 | Budi |
| C003 | Citra |

Two GL accounts are also created:

| Account ID | Account | Type |
|---|---|---|
| GL-CASH | Cash on Hand | Asset |
| GL-DEPOSITS | Customer Deposits | Liability |

## 12. Step 9 — Day 1: Customer Deposits

Simulate three customer deposits.

### Transaction 1 — Adi deposits Rp10 million

```bash
curl -X POST http://localhost:8080/deposit \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C001","amount":10000000}'
```

### Transaction 2 — Budi deposits Rp5 million

```bash
curl -X POST http://localhost:8080/deposit \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C002","amount":5000000}'
```

### Transaction 3 — Citra deposits Rp15 million

```bash
curl -X POST http://localhost:8080/deposit \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C003","amount":15000000}'
```

### Verify Customer Balances

```bash
curl http://localhost:8080/customers
```

Expected:

| Customer | Balance |
|---|---:|
| Adi | Rp10,000,000 |
| Budi | Rp5,000,000 |
| Citra | Rp15,000,000 |
| **Total** | **Rp30,000,000** |

### Verify General Ledger

```bash
curl http://localhost:8080/gl/balances
```

Expected:

| Account | Type | Balance |
|---|---|---:|
| Cash on Hand | Asset | Rp30,000,000 |
| Customer Deposits | Liability | Rp30,000,000 |

Accounting explanation:

When customers deposit money:

- Debit Cash on Hand.
- Credit the respective customer subledger account.

The bank receives cash and creates an equivalent liability to its customers.

## 13. Step 10 — Day 2: Internal Transfers

Simulate three transfers.

### Transaction 4 — Adi transfers Rp2 million to Budi

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"C001","to_account_id":"C002","amount":2000000}'
```

### Transaction 5 — Budi transfers Rp1 million to Citra

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"C002","to_account_id":"C003","amount":1000000}'
```

### Transaction 6 — Citra transfers Rp3 million to Adi

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"from_account_id":"C003","to_account_id":"C001","amount":3000000}'
```

### Verify Customer Balances

```bash
curl http://localhost:8080/customers
```

Expected:

| Customer | Balance |
|---|---:|
| Adi | Rp11,000,000 |
| Budi | Rp6,000,000 |
| Citra | Rp13,000,000 |
| **Total** | **Rp30,000,000** |

### Verify General Ledger

```bash
curl http://localhost:8080/gl/balances
```

Expected:

- Cash on Hand: Rp30 million.
- Customer Deposits: Rp30 million.
- Balanced: true.

Accounting explanation:

For an internal transfer:

- Debit the sender's customer subledger account.
- Credit the receiver's customer subledger account.

The bank's total cash and total customer deposit liability remain unchanged.

## 14. Step 11 — Day 3: Customer Withdrawals

Simulate two withdrawals.

### Transaction 7 — Adi withdraws Rp2 million

```bash
curl -X POST http://localhost:8080/withdraw \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C001","amount":2000000}'
```

### Transaction 8 — Citra withdraws Rp8 million

```bash
curl -X POST http://localhost:8080/withdraw \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C003","amount":8000000}'
```

### Verify Customer Balances

```bash
curl http://localhost:8080/customers
```

Expected:

| Customer | Balance |
|---|---:|
| Adi | Rp9,000,000 |
| Budi | Rp6,000,000 |
| Citra | Rp5,000,000 |
| **Total** | **Rp20,000,000** |

### Verify General Ledger

```bash
curl http://localhost:8080/gl/balances
```

Expected:

| Account | Type | Balance |
|---|---|---:|
| Cash on Hand | Asset | Rp20,000,000 |
| Customer Deposits | Liability | Rp20,000,000 |

Accounting explanation:

When customers withdraw money:

- Debit the customer subledger account.
- Credit Cash on Hand.

Both the bank's cash asset and its liability to the customer decrease.

## 15. Step 12 — Inspect the PostgreSQL Database

Enter PostgreSQL from the Cloud Shell terminal:

```bash
docker compose exec db psql -U bankgl -d bankgl
```

The PostgreSQL prompt should appear:

```text
bankgl=#
```

### SQL 1 — Inspect Individual Journal Entries

Run:

```sql
SELECT
    transaction_id,
    transaction_type,
    description,
    account_id,
    debit,
    credit
FROM transactions
ORDER BY created_at, id;
```

Expected: 16 journal lines.

Each financial transaction generates two accounting journal entries.

Example: Adi deposits Rp10 million.

| Account | Debit | Credit |
|---|---:|---:|
| GL-CASH | 10,000,000 | 0 |
| C001 | 0 | 10,000,000 |

Example: Adi transfers Rp2 million to Budi.

| Account | Debit | Credit |
|---|---:|---:|
| C001 | 2,000,000 | 0 |
| C002 | 0 | 2,000,000 |

Example: Adi withdraws Rp2 million.

| Account | Debit | Credit |
|---|---:|---:|
| C001 | 2,000,000 | 0 |
| GL-CASH | 0 | 2,000,000 |

**Purpose of SQL 1:** Inspect the actual accounting journal records and understand how each banking transaction is posted.

### SQL 2 — Validate Double-Entry Accounting

Run:

```sql
SELECT
    transaction_id,
    transaction_type,
    SUM(debit) AS total_debit,
    SUM(credit) AS total_credit,
    SUM(debit) = SUM(credit) AS balanced
FROM transactions
GROUP BY transaction_id, transaction_type
ORDER BY transaction_type, transaction_id;
```

Expected: Eight rows, each showing:

```text
balanced = t
```

Explanation:

| SQL component | Purpose |
|---|---|
| SUM(debit) | Calculate total debit |
| SUM(credit) | Calculate total credit |
| GROUP BY | Group journal lines by transaction |
| = | Compare debit and credit |
| balanced | Show whether the transaction is balanced |

**Purpose of SQL 2:** Validate that every financial transaction follows the double-entry accounting principle.

### Difference Between SQL 1 and SQL 2

| Aspect | SQL 1 | SQL 2 |
|---|---|---|
| Purpose | Inspect journal entries | Validate journal entries |
| Output | Individual journal lines | Aggregated totals |
| Detail | Account-level | Transaction-level |
| Uses SUM | No | Yes |
| Uses GROUP BY | No | Yes |
| Main question | What was recorded? | Is it balanced? |

In simple terms:

- SQL 1 is an accounting journal viewer.
- SQL 2 is an accounting reconciliation check.

### Exit PostgreSQL

```sql
\q
```

This returns you to the Google Cloud Shell terminal.

## 16. Step 13 — Final Reconciliation

The eight banking transactions generated:

| Transaction Type | Number of Transactions | Journal Lines |
|---|---:|---:|
| Deposit | 3 | 6 |
| Transfer | 3 | 6 |
| Withdrawal | 2 | 4 |
| **Total** | **8** | **16** |

### Final Customer Balances

| Customer | Balance |
|---|---:|
| Adi | Rp9,000,000 |
| Budi | Rp6,000,000 |
| Citra | Rp5,000,000 |
| **Total** | **Rp20,000,000** |

### Final General Ledger

| Account | Type | Balance |
|---|---|---:|
| Cash on Hand | Asset | Rp20,000,000 |
| Customer Deposits | Liability | Rp20,000,000 |

### Accounting Equation

Assets = Liabilities

Rp20,000,000 = Rp20,000,000

The General Ledger reconciliation is successful.

Every individual transaction also satisfies:

Total Debit = Total Credit.

## 17. Step 14 — Test an Invalid Transaction (Optional)

An additional demonstration is to test insufficient funds.

Citra has only Rp5 million remaining.

Attempt to withdraw Rp10 million:

```bash
curl -X POST http://localhost:8080/withdraw \
  -H "Content-Type: application/json" \
  -d '{"account_id":"C003","amount":10000000}'
```

Expected behavior:

The application should reject the withdrawal because the customer does not have sufficient funds.

Check the balance again:

```bash
curl http://localhost:8080/balance/C003
```

It should remain Rp5 million.

This demonstrates transaction validation and protection against an overdraft in the simplified application.

## 18. Step 15 — Stop and Restart the Application

Stop the application and database containers:

```bash
docker compose down
```

This stops the containers but preserves the named PostgreSQL volume.

Start again:

```bash
docker compose up -d
```

Check:

```bash
docker compose ps
```

The customer accounts and transaction records should remain available.

To permanently reset the simulation:

```bash
docker compose down -v
```

**Warning:** This command deletes the PostgreSQL data volume. Use it only when you want to reset the database and start again from the initial seed data.

## 19. Key Lessons Learned

### Lesson 1 — Core Banking and Accounting Are Different

Core Banking processes the customer transaction.

The Accounting Engine translates that transaction into debit and credit entries.

The General Ledger aggregates accounting records into financial account balances.

### Lesson 2 — A Banking Transaction Generates Accounting Entries

A transaction is not simply an update to a customer balance.

It creates journal entries that represent the financial impact of the transaction.

### Lesson 3 — Customer Subledger and General Ledger

Customer accounts represent individual customer balances.

The General Ledger represents broader accounting accounts.

In this simulation, Customer Deposits is calculated from the customer subledger rather than being posted independently as a separate control-account journal entry.

### Lesson 4 — Double-Entry Accounting

Every financial transaction must have equal debit and credit amounts.

This is the fundamental accounting integrity principle demonstrated by the workshop.

### Lesson 5 — SQL Supports Accounting Verification

SQL 1 helps inspect individual accounting records.

SQL 2 helps verify debit-credit equality.

Together, they demonstrate how database queries support accounting reconciliation.

### Lesson 6 — Ephemeral Compute and Persistent Storage

The Go application runs inside a Docker container.

PostgreSQL stores its data in a persistent Docker volume.

The application container can be stopped and recreated without losing database records.

This demonstrates:

**Ephemeral Compute, Persistent Storage.**

### Lesson 7 — Go Dependency Management

`go.mod` defines module dependencies.

`go.sum` provides dependency verification checksums.

Use `go mod tidy` to maintain these files.

### Lesson 8 — Git and GitHub Authentication

Git author identity and GitHub authentication are different concepts.

Git configuration identifies the commit author, while GitHub CLI authenticates the user to access the repository.

Browser-based authentication through `gh auth login` is a convenient approach in Google Cloud Shell.

---

## 20. Workshop Completion Checklist

| Activity | Result |
|---|---|
| Clone GitHub repository | Completed |
| Configure GitHub authentication | Completed |
| Generate go.sum | Completed |
| Run Go accounting tests | Passed |
| Compile Go application | Passed |
| Build Docker application | Passed |
| Start PostgreSQL | Healthy |
| Start BankGL API | Running |
| Retrieve customer data | Passed |
| Execute 3 deposits | Passed |
| Execute 3 transfers | Passed |
| Execute 2 withdrawals | Passed |
| Inspect PostgreSQL journals | 16 lines |
| Validate debit and credit | 8/8 balanced |
| Reconcile General Ledger | Passed |

---

## 21. Important Limitations

BankGL is a simplified educational simulation, not a production banking platform.

It does not implement:

- Authentication and authorization.
- Maker-checker approval.
- Interest calculation.
- Loan management.
- Payment network integration.
- Full chart of accounts.
- Period closing.
- Reversal workflows.
- Regulatory reporting.
- Full audit and reconciliation controls.

The Customer Deposits GL balance is calculated from customer subledger entries rather than independently posted to a separate control account.

The simulation assumes customer deposits are backed by cash and excludes bank capital, other assets, expenses and other liabilities.

---

## 22. Final Takeaway

BankGL demonstrates the relationship between Core Banking, Accounting Engine, Customer Subledger and General Ledger.

The workshop takes participants through a complete transaction lifecycle:

**Customer Transaction → Accounting Journal → PostgreSQL → General Ledger → Reconciliation**

The final simulation demonstrates eight banking transactions, 16 accounting journal lines, and successful debit-credit validation.

**BankGL — Core Banking and General Ledger Simulation.**
