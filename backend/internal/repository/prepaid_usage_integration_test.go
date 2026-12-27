//go:build integration

package repository

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func prepaidTestFixture(t *testing.T) (batchBillingFixture, service.PrepaidUsageReservation) {
	t.Helper()
	f := newBatchBillingFixture(t, testEntClient(t), 10)
	return f, service.PrepaidUsageReservation{
		Key:    service.PrepaidUsageKey{APIKeyID: f.keyA, RequestID: "prepaid:" + uuid.NewString(), PayloadHash: "request-original"},
		UserID: f.userID, AccountID: f.accountP, Model: "test-model", Amount: 7,
	}
}

func requirePrepaidWallet(t *testing.T, userID int64, balance, frozen string) {
	t.Helper()
	var gotBalance, gotFrozen string
	require.NoError(t, integrationDB.QueryRow(`
		SELECT balance::text, frozen_balance::text FROM users WHERE id = $1
	`, userID).Scan(&gotBalance, &gotFrozen))
	require.Equal(t, balance, gotBalance)
	require.Equal(t, frozen, gotFrozen)
}

func prepaidTestCharge(hold service.PrepaidUsageReservation, cost float64) *service.UsageBillingCommand {
	return &service.UsageBillingCommand{
		RequestID: hold.Key.RequestID, APIKeyID: hold.Key.APIKeyID, RequestPayloadHash: hold.Key.PayloadHash,
		UserID: hold.UserID, AccountID: hold.AccountID, Model: hold.Model, BalanceCost: cost,
		APIKeyQuotaCost: cost,
	}
}

func TestPrepaidUsageCrashAndRetry(t *testing.T) {
	ctx := context.Background()
	f, hold := prepaidTestFixture(t)
	beforeCrash := &usageBillingRepository{db: integrationDB}
	require.NoError(t, beforeCrash.ReservePrepaidUsage(ctx, hold))
	requirePrepaidWallet(t, f.userID, "3.00000000", "7.00000000")

	// New instances share only the durable database state.
	restart := &usageBillingRepository{db: integrationDB}
	state, err := restart.GetPrepaidUsageState(ctx, hold.Key)
	require.NoError(t, err)
	require.Equal(t, "held", state)
	require.ErrorIs(t, restart.ReservePrepaidUsage(ctx, hold), service.ErrPrepaidRequestExists)
	_, err = restart.SettlePrepaidUsage(ctx, hold.Key)
	require.ErrorIs(t, err, service.ErrPrepaidRequestNotReady)
	conflict := hold
	conflict.Key.PayloadHash = "different-request"
	require.ErrorIs(t, restart.ReservePrepaidUsage(ctx, conflict), service.ErrPrepaidRequestConflict)

	cmd := prepaidTestCharge(hold, 12)
	require.NoError(t, restart.StagePrepaidUsage(ctx, hold.Key, cmd))
	require.NoError(t, restart.StagePrepaidUsage(ctx, hold.Key, prepaidTestCharge(hold, 12)))
	require.ErrorIs(t, restart.StagePrepaidUsage(ctx, hold.Key, prepaidTestCharge(hold, 4)), service.ErrPrepaidRequestConflict)
	requirePrepaidWallet(t, f.userID, "3.00000000", "7.00000000")

	var wg sync.WaitGroup
	results := make([]*service.UsageBillingApplyResult, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = (&usageBillingRepository{db: integrationDB}).SettlePrepaidUsage(ctx, hold.Key)
		}()
	}
	wg.Wait()
	require.NoError(t, errs[0])
	require.NoError(t, errs[1])
	require.NotEqual(t, results[0].Applied, results[1].Applied)
	require.Equal(t, 7.0, *results[0].PrepaidBalanceCost)
	require.Equal(t, 7.0, *results[1].PrepaidBalanceCost)
	require.ErrorIs(t, restart.ReservePrepaidUsage(ctx, hold), service.ErrPrepaidRequestExists)
	requirePrepaidWallet(t, f.userID, "3.00000000", "0.00000000")
	stateAfter := readBatchBillingState(t, ctx, f)
	require.Equal(t, "7.00000000", stateAfter.settledBalance)
	require.Equal(t, 1, stateAfter.settledRows)
	require.Equal(t, 1, stateAfter.dedupRows)
	require.Equal(t, "7.00000000", stateAfter.keyAUsed)
}

func TestPrepaidUsageConcurrentHoldsKeepWalletNonnegative(t *testing.T) {
	ctx := context.Background()
	f, first := prepaidTestFixture(t)
	second := first
	second.Key.RequestID = "prepaid:" + uuid.NewString()
	errs := make(chan error, 2)
	for _, hold := range []service.PrepaidUsageReservation{first, second} {
		go func() { errs <- (&usageBillingRepository{db: integrationDB}).ReservePrepaidUsage(ctx, hold) }()
	}
	err1, err2 := <-errs, <-errs
	require.True(t, (err1 == nil && errors.Is(err2, service.ErrInsufficientBalance)) ||
		(err2 == nil && errors.Is(err1, service.ErrInsufficientBalance)), "%v, %v", err1, err2)
	requirePrepaidWallet(t, f.userID, "3.00000000", "7.00000000")
}

func TestPrepaidUsageFailoverHoldMove(t *testing.T) {
	ctx := context.Background()
	f, first := prepaidTestFixture(t)
	first.GatewayTraceID = uuid.NewString()
	repo := &usageBillingRepository{db: integrationDB}
	require.NoError(t, repo.ReservePrepaidUsage(ctx, first))
	previous := service.PrepaidUsageAttempt{AccountID: first.AccountID, UpstreamRequestID: "vendor-first"}
	next := first
	next.AccountID, next.Amount, next.Model = f.accountQ, 11, "fallback-model"
	require.ErrorIs(t, repo.MovePrepaidUsageHold(ctx, next, previous), service.ErrInsufficientBalance)
	requirePrepaidWallet(t, f.userID, "3.00000000", "7.00000000")

	next.Amount = 9
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- repo.MovePrepaidUsageHold(ctx, next, previous) }()
	}
	err1, err2 := <-errs, <-errs
	require.True(t, (err1 == nil && errors.Is(err2, service.ErrPrepaidRequestConflict)) ||
		(err2 == nil && errors.Is(err1, service.ErrPrepaidRequestConflict)), "%v, %v", err1, err2)
	requirePrepaidWallet(t, f.userID, "1.00000000", "9.00000000")
	var superseded int
	var oldProviderID string
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT jsonb_array_length(superseded_attempts), superseded_attempts->0->>'upstream_request_id'
		FROM prepaid_usage_requests WHERE api_key_id = $1 AND request_id = $2
	`, first.Key.APIKeyID, first.Key.RequestID).Scan(&superseded, &oldProviderID))
	require.Equal(t, 1, superseded)
	require.Equal(t, "vendor-first", oldProviderID)
	require.ErrorIs(t, repo.StagePrepaidUsage(ctx, first.Key, prepaidTestCharge(first, 6)), service.ErrPrepaidRequestConflict)
	require.NoError(t, repo.StagePrepaidUsage(ctx, next.Key, prepaidTestCharge(next, 5)))
	settled, err := repo.SettlePrepaidUsage(ctx, next.Key)
	require.NoError(t, err)
	require.True(t, settled.Applied)
	requirePrepaidWallet(t, f.userID, "5.00000000", "0.00000000")
	require.Equal(t, 1, readBatchBillingState(t, ctx, f).settledRows)
}

func TestPrepaidUsageReceiptFailureLeavesReadyForRetry(t *testing.T) {
	ctx := context.Background()
	f, hold := prepaidTestFixture(t)
	repo := &usageBillingRepository{db: integrationDB}
	require.NoError(t, repo.ReservePrepaidUsage(ctx, hold))
	require.NoError(t, repo.StagePrepaidUsage(ctx, hold.Key, prepaidTestCharge(hold, 2.5)))
	_, err := integrationDB.Exec(`
		INSERT INTO usage_billing_settlements (request_id, api_key_id, user_id, account_id, balance_cost, subscription_cost)
		VALUES ($1, $2, $3, $4, 1, 0)
	`, hold.Key.RequestID, hold.Key.APIKeyID, hold.UserID, hold.AccountID)
	require.NoError(t, err)
	_, err = repo.SettlePrepaidUsage(ctx, hold.Key)
	require.ErrorContains(t, err, "record usage billing settlements")
	requirePrepaidWallet(t, f.userID, "3.00000000", "7.00000000")
	state, err := repo.GetPrepaidUsageState(ctx, hold.Key)
	require.NoError(t, err)
	require.Equal(t, service.PrepaidUsageReady, state)
	require.Zero(t, readBatchBillingState(t, ctx, f).dedupRows)

	_, err = integrationDB.Exec("DELETE FROM usage_billing_settlements WHERE request_id = $1 AND api_key_id = $2", hold.Key.RequestID, hold.Key.APIKeyID)
	require.NoError(t, err)
	res, err := (&usageBillingRepository{db: integrationDB}).SettlePrepaidUsage(ctx, hold.Key)
	require.NoError(t, err)
	require.True(t, res.Applied)
	require.Equal(t, 2.5, *res.PrepaidBalanceCost)
	requirePrepaidWallet(t, f.userID, "7.50000000", "0.00000000")
}
