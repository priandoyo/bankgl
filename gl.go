package main

import (
	"context"
)

type GLAccountBalance struct {
	AccountID string `json:"account_id"`
	Account   string `json:"account"`
	Type      string `json:"type"`
	Balance   int64  `json:"balance"`
}

type GLResponse struct {
	Accounts      []GLAccountBalance `json:"accounts"`
	TotalAssets   int64              `json:"total_assets"`
	TotalLiability int64             `json:"total_liabilities"`
	Balanced      bool               `json:"balanced"`
	Currency      string             `json:"currency"`
}

func (b *Bank) GetGLBalances(ctx context.Context) (GLResponse, error) {
	var cashBalance int64

	err := b.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(debit - credit), 0)::BIGINT
		FROM transactions
		WHERE account_id = $1
	`, cashAccountID).Scan(&cashBalance)

	if err != nil {
		return GLResponse{}, err
	}

	var depositBalance int64

	err = b.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(t.credit - t.debit), 0)::BIGINT
		FROM accounts a
		LEFT JOIN transactions t ON t.account_id = a.account_id
		WHERE a.account_type = 'CUSTOMER'
		  AND a.parent_gl_id = 'GL-DEPOSITS'
	`).Scan(&depositBalance)

	if err != nil {
		return GLResponse{}, err
	}

	result := GLResponse{
		Accounts: []GLAccountBalance{
			{
				AccountID: "GL-CASH",
				Account:   "Cash on Hand",
				Type:      "ASSET",
				Balance:   cashBalance,
			},
			{
				AccountID: "GL-DEPOSITS",
				Account:   "Customer Deposits",
				Type:      "LIABILITY",
				Balance:   depositBalance,
			},
		},
		TotalAssets:    cashBalance,
		TotalLiability: depositBalance,
		Balanced:       cashBalance == depositBalance,
		Currency:       "IDR",
	}

	return result, nil
}
