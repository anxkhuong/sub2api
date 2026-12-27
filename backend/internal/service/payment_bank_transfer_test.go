//go:build unit

package service

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/stretchr/testify/require"
)

func TestBankTransferReconciliation(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	migration, err := os.ReadFile("../../migrations/261_vietqr_bank_transfers.sql")
	require.NoError(t, err)
	schema := strings.ReplaceAll(string(migration), "TIMESTAMPTZ", "DATETIME")
	require.NoError(t, client.Driver().Exec(ctx, schema, []any{}, nil))

	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusPending, time.Now())
	order, err = client.PaymentOrder.UpdateOneID(order.ID).
		SetOrderType(payment.OrderTypeBalance).
		SetPaymentType(payment.TypeVietQR).
		SetProviderKey(payment.TypeVietQR).
		SetOutTradeNo("SB4KM7QX").
		SetPaymentTradeNo("").
		SetPayAmount(50_000).
		ClearPaidAt().
		Save(ctx)
	require.NoError(t, err)

	var credited float64
	userRepo := &mockUserRepo{getByIDUser: &User{ID: order.UserID}}
	userRepo.updateBalanceFn = func(_ context.Context, _ int64, amount float64) error {
		credited += amount
		return nil
	}
	svc := &PaymentService{
		entClient: client, userRepo: userRepo,
		redeemService: NewRedeemService(&paymentFulfillmentRedeemRepo{}, userRepo, nil, &paymentFulfillmentRedeemCacheStub{}, nil, client, nil, nil),
	}
	event := provider.BankTransfer{Code: order.OutTradeNo, OccurredAt: time.Now().Unix(), Direction: "in", Amount: 49_999, ID: "wrong-amount", BalanceOK: true}
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))

	event.Amount = 50_000
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"), "a repeated ID must keep its initial transfer data")
	event.ID, event.BalanceOK = "bad-balance", false
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	event.ID, event.Direction, event.BalanceOK = "outgoing", "out", true
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	require.Zero(t, credited)

	event.ID, event.Direction = "confirmed", "in"
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	event.ID = "second-transfer"
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	require.Equal(t, order.Amount, credited)
	order, err = client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, order.Status)
	require.Equal(t, "confirmed", order.PaymentTradeNo)

	reviews, total, err := svc.ListBankTransferReviews(ctx, 1, 20)
	require.NoError(t, err)
	require.Equal(t, int64(4), total)
	reasons := make(map[string]string)
	for _, review := range reviews {
		reasons[review.ID] = review.Reason
	}
	require.Equal(t, map[string]string{
		"wrong-amount": "amount_mismatch", "bad-balance": "balance_mismatch",
		"outgoing": "outgoing", "second-transfer": "order_unavailable",
	}, reasons)
}
