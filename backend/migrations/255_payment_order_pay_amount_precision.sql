-- Provider amounts can have three fractional digits (for example KWD).
-- Keep the existing integer range and the separate wallet fields unchanged.
ALTER TABLE payment_orders ALTER COLUMN pay_amount TYPE NUMERIC(21,3);
