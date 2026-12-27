//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func TestPaymentOrderPreservesProviderAmountPrecision(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	id := uuid.NewString()
	user := mustCreateUser(t, client, &service.User{Email: id + "@example.com", PasswordHash: "test"})
	order, err := client.PaymentOrder.Create().
		SetUserID(user.ID).
		SetUserEmail(user.Email).
		SetUserName(user.Username).
		SetAmount(100).
		SetPayAmount(12.469).
		SetRechargeCode(id).
		SetOutTradeNo(id).
		SetPaymentType(payment.TypeStripe).
		SetPaymentTradeNo("").
		SetProviderSnapshot(map[string]any{"currency": "KWD"}).
		SetExpiresAt(time.Now().Add(time.Hour)).
		SetClientIP("127.0.0.1").
		SetSrcHost("example.com").
		Save(ctx)
	require.NoError(t, err)
	reloaded, err := client.PaymentOrder.Get(ctx, order.ID)
	require.NoError(t, err)
	require.Equal(t, 12.469, reloaded.PayAmount)
	require.Equal(t, 100.0, reloaded.Amount)
}
