ALTER TABLE vietqr_bank_transfers ADD COLUMN reviewed_by BIGINT;
ALTER TABLE vietqr_bank_transfers ADD COLUMN reviewed_at TIMESTAMPTZ;
ALTER TABLE vietqr_bank_transfers ADD COLUMN review_note TEXT;
