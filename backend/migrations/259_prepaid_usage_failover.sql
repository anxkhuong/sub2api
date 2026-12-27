ALTER TABLE prepaid_usage_requests
    ADD COLUMN superseded_attempts JSONB NOT NULL DEFAULT '[]'::jsonb;
