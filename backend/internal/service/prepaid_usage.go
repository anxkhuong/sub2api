package service

import (
	"context"
	"errors"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrPrepaidRequestExists    = infraerrors.Conflict("PREPAID_REQUEST_EXISTS", "Request already accepted. Do not resubmit with a different idempotency key to recover it.")
	ErrPrepaidRequestConflict  = infraerrors.Conflict("PREPAID_REQUEST_CONFLICT", "Idempotency key is already bound to a different request.")
	ErrPrepaidRequestNotReady  = errors.New("prepaid usage has no durable settlement command")
	ErrPrepaidUsageUnavailable = infraerrors.ServiceUnavailable("PREPAID_USAGE_UNAVAILABLE", "Usage could not be confirmed. The request may be pending reconciliation.")
)

const PrepaidUsageReady = "ready"

type PrepaidUsageKey struct {
	APIKeyID    int64
	RequestID   string
	PayloadHash string
}

type PrepaidUsageReservation struct {
	Key               PrepaidUsageKey
	UserID, AccountID int64
	Model             string
	Amount            float64
	GatewayTraceID    string
}

type PrepaidUsageAttempt struct {
	AccountID         int64
	Number            int // zero-based, matches the number of superseded attempts
	UpstreamRequestID string
}

// PrepaidUsageRepository keeps the upstream intent, hold and settlement in
// PostgreSQL. Stage and Settle are separate so a crash after staging can be
// recovered without calling the upstream again.
type PrepaidUsageRepository interface {
	GetPrepaidUsageState(context.Context, PrepaidUsageKey) (string, error)
	ReservePrepaidUsage(context.Context, PrepaidUsageReservation) error
	MovePrepaidUsageHold(context.Context, PrepaidUsageReservation, PrepaidUsageAttempt) error
	StagePrepaidUsage(context.Context, PrepaidUsageKey, *UsageBillingCommand) error
	SettlePrepaidUsage(context.Context, PrepaidUsageKey) (*UsageBillingApplyResult, error)
}

func (c *UsageBillingLaneCombiner) GetPrepaidUsageState(ctx context.Context, key PrepaidUsageKey) (string, error) {
	if repo, ok := c.repo.(PrepaidUsageRepository); ok {
		return repo.GetPrepaidUsageState(ctx, key)
	}
	return "", ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) ReservePrepaidUsage(ctx context.Context, hold PrepaidUsageReservation) error {
	if repo, ok := c.repo.(PrepaidUsageRepository); ok {
		return repo.ReservePrepaidUsage(ctx, hold)
	}
	return ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) MovePrepaidUsageHold(ctx context.Context, hold PrepaidUsageReservation, previous PrepaidUsageAttempt) error {
	if repo, ok := c.repo.(PrepaidUsageRepository); ok {
		return repo.MovePrepaidUsageHold(ctx, hold, previous)
	}
	return ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) StagePrepaidUsage(ctx context.Context, key PrepaidUsageKey, cmd *UsageBillingCommand) error {
	if repo, ok := c.repo.(PrepaidUsageRepository); ok {
		return repo.StagePrepaidUsage(ctx, key, cmd)
	}
	return ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) SettlePrepaidUsage(ctx context.Context, key PrepaidUsageKey) (*UsageBillingApplyResult, error) {
	if repo, ok := c.repo.(PrepaidUsageRepository); ok {
		return repo.SettlePrepaidUsage(ctx, key)
	}
	return nil, ErrPrepaidUsageUnavailable
}
