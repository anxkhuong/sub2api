package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/shopspring/decimal"
)

func (r *usageBillingRepository) GetPrepaidUsageState(ctx context.Context, key service.PrepaidUsageKey) (string, error) {
	var state, payload string
	err := r.db.QueryRowContext(ctx, `
		SELECT state, payload_hash FROM prepaid_usage_requests
		WHERE api_key_id = $1 AND request_id = $2
	`, key.APIKeyID, key.RequestID).Scan(&state, &payload)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err == nil && payload != key.PayloadHash {
		return "", service.ErrPrepaidRequestConflict
	}
	return state, err
}

func (r *usageBillingRepository) ReservePrepaidUsage(ctx context.Context, hold service.PrepaidUsageReservation) error {
	amount := service.QuantizeUsageBillingAmount(hold.Amount)
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) ||
		hold.Key.APIKeyID <= 0 || hold.Key.RequestID == "" || hold.Key.PayloadHash == "" ||
		hold.UserID <= 0 || hold.AccountID <= 0 || hold.Model == "" {
		return errors.New("invalid prepaid usage reservation")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.ExecContext(ctx, `
		INSERT INTO prepaid_usage_requests (
			api_key_id, request_id, payload_hash, user_id, account_id, model, held_amount, gateway_trace_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, '')::uuid)
		ON CONFLICT (api_key_id, request_id) DO NOTHING
	`, hold.Key.APIKeyID, hold.Key.RequestID, hold.Key.PayloadHash, hold.UserID, hold.AccountID, hold.Model, amount, hold.GatewayTraceID)
	if err != nil {
		return err
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if inserted == 0 {
		var payload string
		if err := tx.QueryRowContext(ctx, `
			SELECT payload_hash FROM prepaid_usage_requests
			WHERE api_key_id = $1 AND request_id = $2
		`, hold.Key.APIKeyID, hold.Key.RequestID).Scan(&payload); err != nil {
			return err
		}
		if payload != hold.Key.PayloadHash {
			return service.ErrPrepaidRequestConflict
		}
		return service.ErrPrepaidRequestExists
	}
	if _, err := reserveUsageBillingBatchImageBalance(ctx, tx, &service.BatchImageBalanceHoldCommand{
		UserID: hold.UserID, HoldAmount: amount,
	}); err != nil {
		if errors.Is(err, service.ErrBatchImageInsufficientBalance) {
			return service.ErrInsufficientBalance
		}
		return err
	}
	return tx.Commit()
}

// MovePrepaidUsageHold advances the same request under its original trace ID.
// A stale attempt or another execution cannot move the hold a second time.
func (r *usageBillingRepository) MovePrepaidUsageHold(ctx context.Context, hold service.PrepaidUsageReservation, previous service.PrepaidUsageAttempt) error {
	amount := service.QuantizeUsageBillingAmount(hold.Amount)
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) || hold.GatewayTraceID == "" ||
		hold.AccountID <= 0 || hold.AccountID == previous.AccountID || hold.Model == "" {
		return errors.New("invalid prepaid failover reservation")
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var frozen decimal.Decimal
	err = tx.QueryRowContext(ctx, `
		SELECT held_amount FROM prepaid_usage_requests
		WHERE api_key_id = $1 AND request_id = $2 AND payload_hash = $3 AND user_id = $4
		  AND gateway_trace_id = $5::uuid AND account_id = $6 AND state = 'held'
		  AND jsonb_array_length(superseded_attempts) = $7
		FOR UPDATE
	`, hold.Key.APIKeyID, hold.Key.RequestID, hold.Key.PayloadHash, hold.UserID,
		hold.GatewayTraceID, previous.AccountID, previous.Number).Scan(&frozen)
	if errors.Is(err, sql.ErrNoRows) {
		return service.ErrPrepaidRequestConflict
	}
	if err != nil {
		return err
	}
	topUp := decimal.NewFromFloat(amount).Sub(frozen)
	if topUp.IsPositive() {
		_, err = reserveUsageBillingBatchImageBalance(ctx, tx, &service.BatchImageBalanceHoldCommand{
			UserID: hold.UserID, HoldAmount: topUp.InexactFloat64(),
		})
		if errors.Is(err, service.ErrBatchImageInsufficientBalance) {
			return service.ErrInsufficientBalance
		}
		if err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE prepaid_usage_requests
		SET superseded_attempts = superseded_attempts || jsonb_build_array(jsonb_build_object(
		        'account_id', account_id, 'model', model, 'upstream_request_id', NULLIF($6::text, ''),
		        'superseded_at', NOW())),
		    account_id = $3, model = $4, held_amount = GREATEST(held_amount, $5), updated_at = NOW()
		WHERE api_key_id = $1 AND request_id = $2
	`, hold.Key.APIKeyID, hold.Key.RequestID, hold.AccountID, hold.Model, amount,
		service.NormalizeProviderTraceID(previous.UpstreamRequestID)); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *usageBillingRepository) StagePrepaidUsage(ctx context.Context, key service.PrepaidUsageKey, cmd *service.UsageBillingCommand) error {
	if cmd == nil || cmd.RequestID != key.RequestID || cmd.APIKeyID != key.APIKeyID ||
		cmd.RequestPayloadHash != key.PayloadHash || cmd.SubscriptionCost != 0 ||
		cmd.BalanceCost < 0 || math.IsNaN(cmd.BalanceCost) || math.IsInf(cmd.BalanceCost, 0) {
		return errors.New("invalid prepaid settlement command")
	}
	cmd.Normalize()
	raw, err := json.Marshal(cmd)
	if err != nil {
		return err
	}
	res, err := r.db.ExecContext(ctx, `
		UPDATE prepaid_usage_requests
		SET state = 'ready', settlement_command = $6::jsonb, updated_at = NOW()
		WHERE api_key_id = $1 AND request_id = $2 AND payload_hash = $3
			AND user_id = $4 AND account_id = $5 AND state = 'held'
	`, key.APIKeyID, key.RequestID, key.PayloadHash, cmd.UserID, cmd.AccountID, string(raw))
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil || count == 1 {
		return err
	}
	var existing sql.NullString
	err = r.db.QueryRowContext(ctx, `
		SELECT settlement_command->>'RequestFingerprint' FROM prepaid_usage_requests
		WHERE api_key_id = $1 AND request_id = $2 AND payload_hash = $3 AND state IN ('ready', 'settled')
	`, key.APIKeyID, key.RequestID, key.PayloadHash).Scan(&existing)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && existing.String != cmd.RequestFingerprint) {
		return service.ErrPrepaidRequestConflict
	}
	return err
}

func (r *usageBillingRepository) SettlePrepaidUsage(ctx context.Context, key service.PrepaidUsageKey) (*service.UsageBillingApplyResult, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var held decimal.Decimal
	var payload, state string
	var command []byte
	var charged sql.NullFloat64
	var traceID sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT payload_hash, state, held_amount, settlement_command, charged_amount, gateway_trace_id::text
		FROM prepaid_usage_requests WHERE api_key_id = $1 AND request_id = $2 FOR UPDATE
	`, key.APIKeyID, key.RequestID).Scan(&payload, &state, &held, &command, &charged, &traceID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrPrepaidRequestNotReady
	}
	if err != nil {
		return nil, err
	}
	if payload != key.PayloadHash {
		return nil, service.ErrPrepaidRequestConflict
	}
	if state == "settled" {
		return &service.UsageBillingApplyResult{PrepaidBalanceCost: &charged.Float64}, nil
	}
	if state != service.PrepaidUsageReady {
		return nil, service.ErrPrepaidRequestNotReady
	}

	var cmd service.UsageBillingCommand
	if err := json.Unmarshal(command, &cmd); err != nil {
		return nil, fmt.Errorf("load prepaid settlement: %w", err)
	}
	applied, err := r.claimUsageBillingKey(ctx, tx, &cmd)
	if err != nil {
		return nil, err
	}
	if !applied {
		// The receipt and intent normally commit together. Do not release a
		// hold based on a dedup row from another billing path.
		return nil, service.ErrPrepaidRequestConflict
	}

	capture := decimal.Min(held, decimal.NewFromFloat(cmd.BalanceCost))
	var newBalance float64
	if err := tx.QueryRowContext(ctx, `
		UPDATE users SET balance = balance + ($1 - $2),
			frozen_balance = frozen_balance - $1, updated_at = NOW()
		WHERE id = $3 AND frozen_balance >= $1
		RETURNING balance
	`, held, capture, cmd.UserID).Scan(&newBalance); err != nil {
		return nil, fmt.Errorf("capture prepaid balance: %w", err)
	}
	balanceCost := capture.InexactFloat64()
	result := &service.UsageBillingApplyResult{Applied: true, NewBalance: &newBalance, PrepaidBalanceCost: &balanceCost}
	effects := cmd
	effects.BalanceCost = 0 // already captured from the frozen amount
	effects.APIKeyQuotaCost = min(effects.APIKeyQuotaCost, balanceCost)
	effects.APIKeyRateLimitCost = min(effects.APIKeyRateLimitCost, balanceCost)
	if err := r.applyUsageBillingEffects(ctx, tx, &effects, result); err != nil {
		return nil, err
	}
	cmd.BalanceCost = balanceCost
	cmd.GatewayTraceID = traceID.String
	if err := recordUsageBillingSettlements(ctx, tx, &cmd); err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE prepaid_usage_requests SET state = 'settled', charged_amount = $3, updated_at = NOW()
		WHERE api_key_id = $1 AND request_id = $2
	`, key.APIKeyID, key.RequestID, capture); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return result, nil
}
