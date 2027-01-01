package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type JournalLine struct {
	AccountID string
	Debit     int64
	Credit    int64
}

func validateJournal(lines []JournalLine) error {
	if len(lines) < 2 {
		return fmt.Errorf("%w: journal needs at least two lines", ErrInvalid)
	}

	var totalDebit int64
	var totalCredit int64

	for _, line := range lines {
		if line.AccountID == "" {
			return fmt.Errorf("%w: missing account ID", ErrInvalid)
		}

		if line.Debit < 0 || line.Credit < 0 {
			return fmt.Errorf("%w: negative journal amount", ErrInvalid)
		}

		// Each journal line must be either debit or credit.
		if (line.Debit > 0) == (line.Credit > 0) {
			return fmt.Errorf("%w: each line must contain either debit or credit", ErrInvalid)
		}

		if line.Debit > 0 {
			if totalDebit > int64(^uint64(0)>>1)-line.Debit {
				return fmt.Errorf("%w: debit total overflow", ErrInvalid)
			}
			totalDebit += line.Debit
		}

		if line.Credit > 0 {
			if totalCredit > int64(^uint64(0)>>1)-line.Credit {
				return fmt.Errorf("%w: credit total overflow", ErrInvalid)
			}
			totalCredit += line.Credit
		}
	}

	if totalDebit != totalCredit {
		return fmt.Errorf("%w: debit (%d) does not equal credit (%d)",
			ErrInvalid, totalDebit, totalCredit)
	}

	if totalDebit == 0 {
		return fmt.Errorf("%w: zero-value journal", ErrInvalid)
	}

	return nil
}

func postJournal(
	ctx context.Context,
	tx pgx.Tx,
	transactionID string,
	transactionType string,
	description string,
	lines []JournalLine,
) error {
	if err := validateJournal(lines); err != nil {
		return err
	}

	for _, line := range lines {
		_, err := tx.Exec(ctx, `
			INSERT INTO transactions (
				transaction_id,
				transaction_type,
				description,
				account_id,
				debit,
				credit
			)
			VALUES ($1, $2, $3, $4, $5, $6)
		`,
			transactionID,
			transactionType,
			description,
			line.AccountID,
			line.Debit,
			line.Credit,
		)

		if err != nil {
			return fmt.Errorf("insert journal line: %w", err)
		}
	}

	return nil
}

func newTransactionID() (string, error) {
	bytes := make([]byte, 16)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return "TX-" + hex.EncodeToString(bytes), nil
}
