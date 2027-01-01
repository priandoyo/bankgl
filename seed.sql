INSERT INTO accounts (
    account_id, name, account_type, normal_side, parent_gl_id
)
VALUES
    ('GL-CASH', 'Cash on Hand', 'GL', 'DEBIT', NULL),
    ('GL-DEPOSITS', 'Customer Deposits', 'GL', 'CREDIT', NULL)
ON CONFLICT (account_id) DO NOTHING;

INSERT INTO accounts (
    account_id, name, account_type, normal_side, parent_gl_id
)
VALUES
    ('C001', 'Adi', 'CUSTOMER', 'CREDIT', 'GL-DEPOSITS'),
    ('C002', 'Budi', 'CUSTOMER', 'CREDIT', 'GL-DEPOSITS'),
    ('C003', 'Citra', 'CUSTOMER', 'CREDIT', 'GL-DEPOSITS')
ON CONFLICT (account_id) DO NOTHING;
