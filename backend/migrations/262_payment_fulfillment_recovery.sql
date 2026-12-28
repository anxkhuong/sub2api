CREATE INDEX IF NOT EXISTS idx_payment_orders_recharge_code
    ON payment_orders (recharge_code);

CREATE INDEX IF NOT EXISTS idx_payment_orders_fulfillment_recovery
    ON payment_orders (updated_at, id)
    WHERE paid_at IS NOT NULL AND status IN ('PAID', 'RECHARGING', 'FAILED');
