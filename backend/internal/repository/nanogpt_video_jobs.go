package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

func (r *usageBillingRepository) StoreNanoGPTVideo(ctx context.Context, hold service.PrepaidUsageReservation, video service.NanoGPTVideoJob) error {
	data, err := json.Marshal(video)
	if err != nil {
		return err
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE prepaid_usage_requests SET nanogpt_video_job = $7::jsonb, updated_at = NOW()
		WHERE api_key_id = $1 AND request_id = $2 AND payload_hash = $3 AND user_id = $4
		  AND account_id = $5 AND gateway_trace_id = $6::uuid AND state = 'held' AND nanogpt_video_job IS NULL
	`, hold.Key.APIKeyID, hold.Key.RequestID, hold.Key.PayloadHash, hold.UserID, hold.AccountID, hold.GatewayTraceID, string(data))
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err == nil && rows != 1 {
		return service.ErrPrepaidRequestConflict
	}
	return err
}

func (r *usageBillingRepository) LoadNanoGPTVideo(ctx context.Context, apiKeyID, userID int64, traceID, requestID string) (*service.NanoGPTVideoRecord, error) {
	record := &service.NanoGPTVideoRecord{}
	record.Hold.Key.APIKeyID, record.Hold.UserID = apiKeyID, userID
	query := `
		SELECT request_id, payload_hash, account_id, model, held_amount, gateway_trace_id::text, state, nanogpt_video_job, created_at
		FROM prepaid_usage_requests WHERE api_key_id = $1 AND user_id = $2 AND nanogpt_video_job IS NOT NULL
	`
	identifier := requestID
	if traceID != "" {
		query += " AND gateway_trace_id = $3::uuid"
		identifier = traceID
	} else {
		query += " AND request_id = $3"
	}
	var data []byte
	err := r.db.QueryRowContext(ctx, query, apiKeyID, userID, identifier).Scan(&record.Hold.Key.RequestID, &record.Hold.Key.PayloadHash, &record.Hold.AccountID,
		&record.Hold.Model, &record.Hold.Amount, &record.Hold.GatewayTraceID, &record.State, &data, &record.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, service.ErrNanoGPTVideoNotFound
	}
	if err != nil {
		return nil, err
	}
	return record, json.Unmarshal(data, &record.Job)
}

// Release only the owner-bound held intent for a provider-confirmed terminal
// failure. A competing settlement or another release cannot return it twice.
func (r *usageBillingRepository) ReleaseNanoGPTVideoHold(ctx context.Context, hold service.PrepaidUsageReservation) error {
	var released int64
	err := r.db.QueryRowContext(ctx, `
		WITH held AS (
			SELECT held_amount FROM prepaid_usage_requests WHERE api_key_id = $1 AND request_id = $2 AND payload_hash = $3
			  AND user_id = $4 AND state = 'held' AND nanogpt_video_job IS NOT NULL FOR UPDATE
		), wallet AS (
			UPDATE users u SET balance = u.balance + held.held_amount, frozen_balance = u.frozen_balance - held.held_amount, updated_at = NOW()
			FROM held WHERE u.id = $4 AND u.frozen_balance >= held.held_amount RETURNING u.id
		)
		UPDATE prepaid_usage_requests SET state = 'released', updated_at = NOW()
		FROM wallet WHERE api_key_id = $1 AND request_id = $2 RETURNING wallet.id
	`, hold.Key.APIKeyID, hold.Key.RequestID, hold.Key.PayloadHash, hold.UserID).Scan(&released)
	if errors.Is(err, sql.ErrNoRows) {
		state, loadErr := r.GetPrepaidUsageState(ctx, hold.Key)
		if loadErr != nil {
			return loadErr
		}
		if state == "released" {
			return nil
		}
		return service.ErrPrepaidRequestConflict
	}
	return err
}
