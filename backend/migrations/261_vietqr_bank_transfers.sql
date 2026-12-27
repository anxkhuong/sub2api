CREATE TABLE IF NOT EXISTS vietqr_bank_transfers (
    id VARCHAR(128) PRIMARY KEY,
    direction VARCHAR(3) NOT NULL CHECK (direction IN ('in', 'out')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    occurred_at TIMESTAMPTZ NOT NULL,
    code VARCHAR(32) NOT NULL DEFAULT '',
    balance_ok BOOLEAN NOT NULL,
    status VARCHAR(24) NOT NULL DEFAULT 'pending_review',
    reason VARCHAR(32) NOT NULL DEFAULT '',
    order_id BIGINT,
    received_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_vietqr_transfers_review
    ON vietqr_bank_transfers (received_at DESC, id)
    WHERE status = 'pending_review';
