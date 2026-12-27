CREATE TABLE IF NOT EXISTS prepaid_usage_requests (
    api_key_id BIGINT NOT NULL,
    request_id TEXT NOT NULL,
    payload_hash TEXT NOT NULL,
    user_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    model TEXT NOT NULL,
    held_amount NUMERIC(20,8) NOT NULL CHECK (held_amount > 0),
    state TEXT NOT NULL DEFAULT 'held' CHECK (state IN ('held', 'ready', 'settled', 'released')),
    settlement_command JSONB,
    charged_amount NUMERIC(20,8),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (api_key_id, request_id),
    CHECK (charged_amount IS NULL OR charged_amount BETWEEN 0 AND held_amount),
    CHECK ((state IN ('ready', 'settled')) = (settlement_command IS NOT NULL)),
    CHECK ((state = 'settled') = (charged_amount IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_prepaid_usage_pending ON prepaid_usage_requests (updated_at)
    WHERE state IN ('held', 'ready');
