package main

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalid     = errors.New("invalid transaction")
	ErrNotFound    = errors.New("account not found")
	ErrInsufficient = errors.New("insufficient funds")
	ErrSameAccount = errors.New("source and destination accounts must differ")
)

const cashAccountID = "GL-CASH"

type Bank struct {
	db *pgxpool.Pool
}

type Customer struct {
	AccountID string `json:"account_id"`
	Name      string `json:"name"`
	Balance   int64  `json:"balance"`
}

type BalanceResponse struct {
	AccountID string `json:"account_id"`
	Name      string `json:"name"`
	Balance   int64  `json:"balance"`
	Currency  string `json:"currency"`
}

type MoneyRequest struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"`
}

type TransferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
}

type TransactionResponse struct {
	TransactionID string `json:"transaction_id"`
	Type          string `json:"type"`
	Amount        int64  `json:"amount"`
	Status        string `json:"status"`
}

func (b *Bank) ListCustomers(ctx context.Context) ([]Customer, error) {
	rows, err := b.db.Query(ctx, `
		SELECT a.account_id, a.name,
			COALESCE(SUM(t.credit - t.debit), 0)::BIGINT AS balance
		FROM accounts a
		LEFT JOIN transactions t ON t.account_id = a.account_id
		WHERE a.account_type = 'CUSTOMER'
		GROUP BY a.account_id, a.name
		ORDER BY a.account_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	customers := make([]Customer, 0)

	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.AccountID, &c.Name, &c.Balance); err != nil {
			return nil, err
		}
		customers = append(customers, c)
	}

	return customers, rows.Err()
}

func (b *Bank) GetBalance(ctx context.Context, accountID string) (BalanceResponse, error) {
	var result BalanceResponse

	err := b.db.QueryRow(ctx, `
		SELECT a.account_id, a.name,
			COALESCE(SUM(t.credit - t.debit), 0)::BIGINT
		FROM accounts a
		LEFT JOIN transactions t ON t.account_id = a.account_id
		WHERE a.account_id = $1 AND a.account_type = 'CUSTOMER'
		GROUP BY a.account_id, a.name
	`, accountID).Scan(&result.AccountID, &result.Name, &result.Balance)

	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrNotFound
	}
	if err != nil {
		return result, err
	}

	result.Currency = "IDR"
	return result, nil
}

func (b *Bank) Deposit(ctx context.Context, accountID string, amount int64) (TransactionResponse, error) {
	if amount <= 0 || accountID == "" {
		return TransactionResponse{}, ErrInvalid
	}

	tx, err := b.db.Begin(ctx)
	if err != nil {
		return TransactionResponse{}, err
	}
	defer tx.Rollback(ctx)

	if err := lockAccounts(ctx, tx, accountID, cashAccountID); err != nil {
		return TransactionResponse{}, err
	}

	if err := ensureCustomer(ctx, tx, accountID); err != nil {
		return TransactionResponse{}, err
	}

	transactionID, err := newTransactionID()
	if err != nil {
		return TransactionResponse{}, err
	}

	lines := []JournalLine{
		{AccountID: cashAccountID, Debit: amount},
		{AccountID: accountID, Credit: amount},
	}

	if err := postJournal(ctx, tx, transactionID, "DEPOSIT", "Customer deposit", lines); err != nil {
		return TransactionResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return TransactionResponse{}, err
	}

	return TransactionResponse{transactionID, "DEPOSIT", amount, "POSTED"}, nil
}

func (b *Bank) Withdraw(ctx context.Context, accountID string, amount int64) (TransactionResponse, error) {
	if amount <= 0 || accountID == "" {
		return TransactionResponse{}, ErrInvalid
	}

	tx, err := b.db.Begin(ctx)
	if err != nil {
		return TransactionResponse{}, err
	}
	defer tx.Rollback(ctx)

	if err := lockAccounts(ctx, tx, accountID, cashAccountID); err != nil {
		return TransactionResponse{}, err
	}

	if err := ensureCustomer(ctx, tx, accountID); err != nil {
		return TransactionResponse{}, err
	}

	balance, err := accountBalance(ctx, tx, accountID)
	if err != nil {
		return TransactionResponse{}, err
	}
	if balance < amount {
		return TransactionResponse{}, ErrInsufficient
	}

	transactionID, err := newTransactionID()
	if err != nil {
		return TransactionResponse{}, err
	}

	lines := []JournalLine{
		{AccountID: accountID, Debit: amount},
		{AccountID: cashAccountID, Credit: amount},
	}

	if err := postJournal(ctx, tx, transactionID, "WITHDRAWAL", "Customer withdrawal", lines); err != nil {
		return TransactionResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return TransactionResponse{}, err
	}

	return TransactionResponse{transactionID, "WITHDRAWAL", amount, "POSTED"}, nil
}

func (b *Bank) Transfer(ctx context.Context, fromID, toID string, amount int64) (TransactionResponse, error) {
	if amount <= 0 || fromID == "" || toID == "" {
		return TransactionResponse{}, ErrInvalid
	}
	if fromID == toID {
		return TransactionResponse{}, ErrSameAccount
	}

	tx, err := b.db.Begin(ctx)
	if err != nil {
		return TransactionResponse{}, err
	}
	defer tx.Rollback(ctx)

	if err := lockAccounts(ctx, tx, fromID, toID); err != nil {
		return TransactionResponse{}, err
	}

	if err := ensureCustomer(ctx, tx, fromID); err != nil {
		return TransactionResponse{}, err
	}
	if err := ensureCustomer(ctx, tx, toID); err != nil {
		return TransactionResponse{}, err
	}

	balance, err := accountBalance(ctx, tx, fromID)
	if err != nil {
		return TransactionResponse{}, err
	}
	if balance < amount {
		return TransactionResponse{}, ErrInsufficient
	}

	transactionID, err := newTransactionID()
	if err != nil {
		return TransactionResponse{}, err
	}

	lines := []JournalLine{
		{AccountID: fromID, Debit: amount},
		{AccountID: toID, Credit: amount},
	}

	if err := postJournal(ctx, tx, transactionID, "TRANSFER", fmt.Sprintf("Transfer from %s to %s", fromID, toID), lines); err != nil {
		return TransactionResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return TransactionResponse{}, err
	}

	return TransactionResponse{transactionID, "TRANSFER", amount, "POSTED"}, nil
}

func lockAccounts(ctx context.Context, tx pgx.Tx, ids ...string) error {
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)

	for _, id := range sorted {
		var foundID string
		err := tx.QueryRow(ctx, `
			SELECT account_id FROM accounts
			WHERE account_id = $1
			FOR UPDATE
		`, id).Scan(&foundID)

		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func ensureCustomer(ctx context.Context, tx pgx.Tx, accountID string) error {
	var accountType string

	err := tx.QueryRow(ctx, `
		SELECT account_type FROM accounts WHERE account_id = $1
	`, accountID).Scan(&accountType)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if accountType != "CUSTOMER" {
		return ErrInvalid
	}

	return nil
}

func accountBalance(ctx context.Context, tx pgx.Tx, accountID string) (int64, error) {
	var balance int64

	err := tx.QueryRow(ctx, `
		SELECT COALESCE(SUM(credit - debit), 0)::BIGINT
		FROM transactions
		WHERE account_id = $1
	`, accountID).Scan(&balance)

	return balance, err
}

// Avoid unused imports if this file is edited during the workshop.
var _ = pgxpool.ErrClosed
