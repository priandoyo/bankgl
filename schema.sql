CREATE TABLE IF NOT EXISTS accounts (
    account_id VARCHAR(30) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    account_type VARCHAR(20) NOT NULL
        CHECK (account_type IN ('CUSTOMER', 'GL')),
    normal_side VARCHAR(10) NOT NULL
        CHECK (normal_side IN ('DEBIT', 'CREDIT')),
    parent_gl_id VARCHAR(30) REFERENCES accounts(account_id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS transactions (
    id BIGSERIAL PRIMARY KEY,
    transaction_id VARCHAR(40) NOT NULL,
    transaction_type VARCHAR(20) NOT NULL,
    description VARCHAR(255) NOT NULL,
    account_id VARCHAR(30) NOT NULL REFERENCES accounts(account_id),
    debit BIGINT NOT NULL DEFAULT 0 CHECK (debit >= 0),
    credit BIGINT NOT NULL DEFAULT 0 CHECK (credit >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CHECK (
        (debit > 0 AND credit = 0)
        OR
        (credit > 0 AND debit = 0)
    )
);

CREATE INDEX IF NOT EXISTS idx_transactions_account
    ON transactions(account_id);

CREATE INDEX IF NOT EXISTS idx_transactions_id
    ON transactions(transaction_id);

CREATE INDEX IF NOT EXISTS idx_transactions_created
    ON transactions(created_at);
