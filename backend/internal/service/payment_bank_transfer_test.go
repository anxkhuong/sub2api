//go:build unit

package service

import (
	"context"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/stretchr/testify/require"
)

func TestBankTransferReconciliation(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	migration, err := os.ReadFile("../../migrations/261_vietqr_bank_transfers.sql")
	require.NoError(t, err)
	schema := strings.ReplaceAll(string(migration), "TIMESTAMPTZ", "DATETIME")
	require.NoError(t, client.Driver().Exec(ctx, schema, []any{}, nil))
	migration, err = os.ReadFile("../../migrations/263_vietqr_bank_transfer_reviews.sql")
	require.NoError(t, err)
	require.NoError(t, client.Driver().Exec(ctx, strings.ReplaceAll(string(migration), "TIMESTAMPTZ", "DATETIME"), []any{}, nil))

	instance, err := client.PaymentProviderInstance.Create().SetProviderKey(payment.TypeVietQR).SetName("Timo").
		SetConfig("{}").SetLimits(`{"vietqr":{"dailyLimit":100000}}`).Save(ctx)
	require.NoError(t, err)

	user, err := client.User.Create().SetEmail("bank-transfer-test@example.com").SetPasswordHash("hash").Save(ctx)
	require.NoError(t, err)
	newOrder := func(code, status string, expiry time.Time) *dbent.PaymentOrder {
		order, err := client.PaymentOrder.Create().SetUserID(user.ID).SetUserEmail(user.Email).SetUserName(user.Username).
			SetOrderType(payment.OrderTypeBalance).SetPaymentType(payment.TypeVietQR).SetProviderKey(payment.TypeVietQR).
			SetProviderInstanceID(strconv.FormatInt(instance.ID, 10)).SetOutTradeNo(code).SetRechargeCode("PAY-" + code).
			SetPaymentTradeNo("").
			SetAmount(80).SetPayAmount(50_000).SetStatus(status).SetCreatedAt(time.Now().Add(-time.Hour)).
			SetExpiresAt(expiry).SetClientIP("127.0.0.1").SetSrcHost("api.example.com").Save(ctx)
		require.NoError(t, err)
		return order
	}
	order := newOrder("SB4KM7QX", OrderStatusPending, time.Now().Add(time.Hour))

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

	late := newOrder("SB4KM7QY", OrderStatusExpired, time.Now().Add(-time.Minute))
	event.ID, event.Code = "late-transfer", late.OutTradeNo
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	reviews, _, err = svc.ListBankTransferReviews(ctx, 1, 20)
	require.NoError(t, err)
	for _, review := range reviews {
		reasons[review.ID] = review.Reason
	}
	require.Equal(t, "transfer_after_expiry", reasons[event.ID])
	require.Equal(t, OrderStatusExpired, client.PaymentOrder.GetX(ctx, late.ID).Status)

	matching := newOrder("SB4KM7QZ", OrderStatusExpired, time.Now().Add(-time.Minute))
	event.ID, event.Code, event.OccurredAt = "timely-transfer", matching.OutTradeNo, matching.ExpiresAt.Unix()
	require.NoError(t, svc.ReceiveBankTransfer(ctx, &event, "SB"))
	require.Equal(t, OrderStatusCompleted, client.PaymentOrder.GetX(ctx, matching.ID).Status)

	destination := newOrder("SB4KM7QW", OrderStatusCancelled, time.Now().Add(time.Minute))
	err = svc.ReviewBankTransfer(ctx, "late-transfer", destination.OutTradeNo, false, 42, " ")
	require.Equal(t, "BANK_TRANSFER_REVIEW_NOTE_REQUIRED", infraerrors.Reason(err))
	require.NoError(t, svc.ReviewBankTransfer(ctx, "late-transfer", destination.OutTradeNo, false, 42, "Approved after bank statement review"))
	require.NoError(t, svc.ReviewBankTransfer(ctx, "late-transfer", destination.OutTradeNo, false, 43, "Retry"))
	require.Equal(t, OrderStatusCompleted, client.PaymentOrder.GetX(ctx, destination.ID).Status)
	var rows entsql.Rows
	require.NoError(t, client.Driver().Query(ctx, `SELECT reviewed_by, review_note, code, order_id
		FROM vietqr_bank_transfers WHERE id = $1`, []any{"late-transfer"}, &rows))
	defer rows.Close()
	require.True(t, rows.Next())
	var reviewer, target int64
	var note, originalCode string
	require.NoError(t, rows.Scan(&reviewer, &note, &originalCode, &target))
	require.NoError(t, rows.Close())
	require.Equal(t, int64(42), reviewer)
	require.Equal(t, "Approved after bank statement review", note)
	require.Equal(t, late.OutTradeNo, originalCode)
	require.Equal(t, destination.ID, target)
	audit := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(destination.ID, 10)),
		paymentauditlog.ActionEQ("ORDER_PAID")).OnlyX(ctx)
	require.Equal(t, "admin:42", audit.Operator)
}
