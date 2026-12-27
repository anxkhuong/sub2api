ALTER TABLE prepaid_usage_requests ADD COLUMN gateway_trace_id UUID;
ALTER TABLE usage_billing_settlements ADD COLUMN gateway_trace_id UUID;
ALTER TABLE usage_billing_settlements ADD COLUMN upstream_request_id VARCHAR(128);

CREATE UNIQUE INDEX idx_prepaid_usage_gateway_trace
    ON prepaid_usage_requests (gateway_trace_id) WHERE gateway_trace_id IS NOT NULL;
CREATE INDEX idx_usage_billing_settlements_gateway_trace
    ON usage_billing_settlements (gateway_trace_id) WHERE gateway_trace_id IS NOT NULL;
