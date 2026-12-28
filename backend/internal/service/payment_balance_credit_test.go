//go:build unit

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/redeemcode"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/stretchr/testify/require"
)

type transactionalPaymentReceiptRepo struct {
	RedeemCodeRepository
	client *dbent.Client
}

func (r transactionalPaymentReceiptRepo) GetByCode(ctx context.Context, code string) (*RedeemCode, error) {
	client := r.client
	if tx := dbent.TxFromContext(ctx); tx != nil {
		client = tx.Client()
	}
	row, err := client.RedeemCode.Query().Where(redeemcode.CodeEQ(code)).Only(ctx)
	if dbent.IsNotFound(err) {
		return nil, ErrRedeemCodeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &RedeemCode{ID: row.ID, Code: row.Code, Type: row.Type, Value: row.Value, Status: row.Status, UsedBy: row.UsedBy}, nil
}

func (r transactionalPaymentReceiptRepo) Create(ctx context.Context, receipt *RedeemCode) error {
	return dbent.TxFromContext(ctx).RedeemCode.Create().
		SetCode(receipt.Code).SetType(receipt.Type).SetValue(receipt.Value).
		SetStatus(receipt.Status).SetNillableUsedBy(receipt.UsedBy).SetNillableUsedAt(receipt.UsedAt).Exec(ctx)
}

func TestPaidBalanceCreditRollsBackAndRecoversExactlyOnce(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	ensurePaymentAuditOrderActionUniqueIndex(t, ctx, client)
	staleAt := time.Now().Add(-paymentFulfillmentLeaseDuration - time.Minute)
	order := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusPaid, staleAt)
	order, err := client.PaymentOrder.UpdateOneID(order.ID).
		SetOrderType(payment.OrderTypeBalance).SetPaymentType(payment.TypeVietQR).SetProviderKey(payment.TypeVietQR).
		SetUpdatedAt(staleAt).Save(ctx)
	require.NoError(t, err)

	receipts := transactionalPaymentReceiptRepo{client: client}
	users := &mockUserRepo{}
	postCreditError := errors.New("simulated interruption during credit")
	failCredit := true
	users.updateBalanceFn = func(ctx context.Context, userID int64, amount float64) error {
		tx := dbent.TxFromContext(ctx)
		require.NotNil(t, tx)
		require.Equal(t, order.UserID, userID)
		if err := tx.User.UpdateOneID(userID).AddBalance(amount).AddTotalRecharged(amount).Exec(ctx); err != nil {
			return err
		}
		if failCredit {
			return postCreditError
		}
		return nil
	}
	svc := &PaymentService{entClient: client, userRepo: users, redeemService: &RedeemService{redeemRepo: receipts}}
	owner, err := client.User.Get(ctx, order.UserID)
	require.NoError(t, err)
	initialBalance := owner.Balance

	require.ErrorIs(t, svc.ExecuteBalanceFulfillment(ctx, order.ID), postCreditError)
	_, err = receipts.GetByCode(ctx, order.RechargeCode)
	require.ErrorIs(t, err, ErrRedeemCodeNotFound)
	owner, err = client.User.Get(ctx, order.UserID)
	require.NoError(t, err)
	require.Equal(t, initialBalance, owner.Balance)

	failCredit = false
	_, err = client.PaymentOrder.UpdateOneID(order.ID).SetUpdatedAt(staleAt).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.RecoverPaidOrders(ctx))
	recovered, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, recovered.Status)
	receipt, err := receipts.GetByCode(ctx, order.RechargeCode)
	require.NoError(t, err)
	require.Equal(t, StatusUsed, receipt.Status)
	require.NotNil(t, receipt.UsedBy)
	require.Equal(t, order.UserID, *receipt.UsedBy)

	// Represent an interruption after credit committed and before completion.
	_, err = client.PaymentOrder.UpdateOneID(order.ID).
		SetStatus(OrderStatusRecharging).ClearCompletedAt().SetUpdatedAt(staleAt).Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.RecoverPaidOrders(ctx))
	owner, err = client.User.Get(ctx, order.UserID)
	require.NoError(t, err)
	require.Equal(t, initialBalance+order.Amount, owner.Balance)
	recovered, err = client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, OrderStatusCompleted, recovered.Status)
}

func TestRecoveryLeavesUnpaidAndActiveOrdersAlone(t *testing.T) {
	ctx := context.Background()
	client := newPaymentConfigServiceTestClient(t)
	staleAt := time.Now().Add(-paymentFulfillmentLeaseDuration - time.Minute)
	unpaid := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusFailed, staleAt)
	_, err := client.PaymentOrder.UpdateOneID(unpaid.ID).ClearPaidAt().SetUpdatedAt(staleAt).Save(ctx)
	require.NoError(t, err)
	active := createPaymentFulfillmentSubscriptionOrder(t, ctx, client, OrderStatusRecharging, time.Now())
	svc := &PaymentService{entClient: client}

	require.NoError(t, svc.RecoverPaidOrders(ctx))
	for _, original := range []*dbent.PaymentOrder{unpaid, active} {
		current, err := client.PaymentOrder.Get(ctx, original.ID)
		require.NoError(t, err)
		require.Equal(t, original.Status, current.Status)
		require.Nil(t, current.CompletedAt)
	}
}
