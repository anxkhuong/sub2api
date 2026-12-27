-- Financial receipts are committed with the debit. Usage logs are a separate
-- projection subject to retention, deletions and logger failures. Receipts
-- must survive deletion of the referenced key or account, so omit those FKs.
CREATE TABLE IF NOT EXISTS usage_billing_settlements (
    request_id TEXT NOT NULL,
    api_key_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    subscription_id BIGINT,
    balance_cost NUMERIC(20,8) NOT NULL,
    subscription_cost NUMERIC(20,8) NOT NULL,
    settled_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (request_id, api_key_id),
    CHECK (balance_cost >= 0 AND subscription_cost >= 0),
    CHECK (balance_cost > 0 OR (subscription_id IS NOT NULL AND subscription_cost > 0))
);

CREATE INDEX IF NOT EXISTS idx_usage_billing_settlements_user_time
    ON usage_billing_settlements (user_id, settled_at);
