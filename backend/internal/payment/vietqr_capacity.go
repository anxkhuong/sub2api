package payment

import (
	"context"
	"strconv"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/ent/predicate"
)

// ReservedOrPaidToday counts unexpired reservations, even across midnight,
// and money already received today, even if fulfillment failed or was refunded.
func ReservedOrPaidToday(now time.Time) predicate.PaymentOrder {
	return paymentorder.Or(
		paymentorder.And(paymentorder.StatusEQ(OrderStatusPending), paymentorder.ExpiresAtGT(now)),
		paymentorder.PaidAtGTE(now.UTC().Truncate(24*time.Hour)),
	)
}

// VietQRInstanceHasCapacity checks limits under a row lock held by the caller's
// transaction. A settlement replaces the reservation for its own order.
func VietQRInstanceHasCapacity(ctx context.Context, client *dbent.Client, instanceID int64, amount float64, now time.Time, settlingOrderID int64) (bool, error) {
	query := client.PaymentProviderInstance.Query().Where(
		paymentproviderinstance.IDEQ(instanceID), paymentproviderinstance.ProviderKeyEQ(TypeVietQR),
	)
	if client.Driver().Dialect() == dialect.Postgres {
		query.ForUpdate()
	}
	instance, err := query.Only(ctx)
	if dbent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	limits := getInstanceChannelLimits(instance, TypeVietQR)
	if settlingOrderID == 0 && (!instance.Enabled ||
		(limits.SingleMin > 0 && amount < limits.SingleMin) ||
		(limits.SingleMax > 0 && amount > limits.SingleMax)) {
		return false, nil
	}
	if limits.DailyLimit <= 0 {
		return true, nil
	}
	var rows []struct {
		Used float64 `json:"used"`
	}
	err = client.PaymentOrder.Query().
		Where(paymentorder.ProviderInstanceIDEQ(strconv.FormatInt(instanceID, 10)),
			paymentorder.IDNEQ(settlingOrderID), ReservedOrPaidToday(now)).
		Aggregate(func(selector *entsql.Selector) string {
			return entsql.As("COALESCE("+entsql.Sum(selector.C(paymentorder.FieldPayAmount))+", 0)", "used")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return false, err
	}
	return len(rows) == 0 || rows[0].Used+amount <= limits.DailyLimit, nil
}
