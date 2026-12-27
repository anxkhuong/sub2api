package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// recordUsageBillingSettlements records the actual USD debits in the same
// transaction as the balances and dedup keys. Callers pass only commands whose
// effects were applied. No usage-log row or live account/key is needed.
func recordUsageBillingSettlements(ctx context.Context, tx *sql.Tx, cmds ...*service.UsageBillingCommand) error {
	var values []string
	var args []any
	for _, cmd := range cmds {
		var balanceCost float64
		if cmd.BalanceCost > 0 {
			balanceCost = cmd.BalanceCost
		}
		var subscriptionID *int64
		var subscriptionCost float64
		if cmd.SubscriptionID != nil && cmd.SubscriptionCost > 0 {
			subscriptionID = cmd.SubscriptionID
			subscriptionCost = cmd.SubscriptionCost
		}
		if !(balanceCost > 0 || subscriptionCost > 0) {
			continue
		}
		start := len(args) + 1
		values = append(values, fmt.Sprintf("($%d, $%d, $%d, $%d, $%d, $%d, $%d, NULLIF($%d, '')::uuid, NULLIF($%d, ''))",
			start, start+1, start+2, start+3, start+4, start+5, start+6, start+7, start+8))
		args = append(args, cmd.RequestID, cmd.APIKeyID, cmd.UserID, cmd.AccountID, subscriptionID, balanceCost, subscriptionCost,
			cmd.GatewayTraceID, service.NormalizeProviderTraceID(cmd.PrepaidUpstreamRequestID))
	}
	if len(values) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO usage_billing_settlements (
			request_id, api_key_id, user_id, account_id, subscription_id, balance_cost, subscription_cost,
			gateway_trace_id, upstream_request_id
		) VALUES `+strings.Join(values, ", "), args...)
	if err != nil {
		return fmt.Errorf("record usage billing settlements: %w", err)
	}
	return nil
}
