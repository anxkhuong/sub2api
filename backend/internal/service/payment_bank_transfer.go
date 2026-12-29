package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/setting"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type BankTransferReview struct {
	ID         string    `json:"id"`
	Direction  string    `json:"direction"`
	Amount     int64     `json:"amount"`
	Code       string    `json:"code"`
	BalanceOK  bool      `json:"balance_ok"`
	OccurredAt time.Time `json:"occurred_at"`
	Reason     string    `json:"reason"`
}

type bankTransferDecision struct {
	adminID      int64
	note         string
	originalCode string
}

func (s *PaymentService) ReceiveBankTransfer(ctx context.Context, transfer *provider.BankTransfer, prefix string) error {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	occurredAt := time.Unix(transfer.OccurredAt, 0).UTC()
	var result sql.Result
	err = client.Driver().Exec(ctx, `
		INSERT INTO vietqr_bank_transfers (id, direction, amount, occurred_at, code, balance_ok)
		VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO NOTHING`,
		[]any{transfer.ID, transfer.Direction, transfer.Amount, occurredAt, transfer.Code, transfer.BalanceOK}, &result)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}

	var orderID int64
	if count == 0 {
		// The first delivery owns the transaction data. A later delivery can only
		// retry fulfillment for the order already paired with it.
		err = bankTransferMatchedOrder(ctx, client, transfer.ID, &orderID)
	} else {
		var reason string
		switch {
		case transfer.Direction != "in":
			reason = "outgoing"
		case !transfer.BalanceOK:
			reason = "balance_mismatch"
		case !provider.IsVietQRReference(transfer.Code) || !strings.HasPrefix(transfer.Code, prefix):
			reason = "unmatched_code"
		default:
			orderID, reason, err = s.matchBankTransfer(ctx, client, transfer.ID, transfer.Code, transfer.Amount, occurredAt, nil)
		}
		if err == nil && reason != "" {
			err = client.Driver().Exec(ctx, `UPDATE vietqr_bank_transfers SET reason = $2 WHERE id = $1`,
				[]any{transfer.ID, reason}, &result)
		}
	}
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.fulfillBankTransfer(ctx, orderID)
}

func bankTransferMatchedOrder(ctx context.Context, client *dbent.Client, id string, orderID *int64) error {
	var rows entsql.Rows
	err := client.Driver().Query(ctx, `SELECT COALESCE(order_id, 0) FROM vietqr_bank_transfers WHERE id = $1`,
		[]any{id}, &rows)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		return rows.Err()
	}
	return rows.Scan(orderID)
}

func (s *PaymentService) matchBankTransfer(ctx context.Context, client *dbent.Client, id, code string, amount int64, occurredAt time.Time, decision *bankTransferDecision) (int64, string, error) {
	query := client.PaymentOrder.Query().
		Where(paymentorder.OutTradeNoEQ(code), paymentorder.ProviderKeyEQ(payment.TypeVietQR))
	if client.Driver().Dialect() == dialect.Postgres {
		// Fulfillment also locks the order before touching the user's balance.
		query.ForUpdate()
	}
	order, err := query.Only(ctx)
	switch {
	case dbent.IsNotFound(err):
		return 0, "unmatched_code", nil
	case err != nil:
		return 0, "", err
	case occurredAt.Unix() < order.CreatedAt.Unix():
		return 0, "transfer_before_order", nil
	case float64(amount) != order.PayAmount:
		return 0, "amount_mismatch", nil
	}
	statuses := []string{OrderStatusPending, OrderStatusExpired}
	switch order.Status {
	case OrderStatusCancelled:
		if decision == nil {
			return 0, "order_cancelled", nil
		}
		statuses = append(statuses, OrderStatusCancelled)
	case OrderStatusPending, OrderStatusExpired:
	default:
		return 0, "order_unavailable", nil
	}
	// The bank reports whole seconds. Use the transfer time, not webhook arrival.
	if decision == nil && occurredAt.Unix() > order.ExpiresAt.Unix() {
		return 0, "transfer_after_expiry", nil
	}
	if err := lockPaymentQuotaUser(ctx, client, order.UserID); err != nil {
		if dbent.IsNotFound(err) {
			return 0, "order_unavailable", nil
		}
		return 0, "", err
	}
	now := time.Now()
	if decision == nil {
		reason, err := checkBankSettlementCapacity(ctx, client, order, now)
		if err != nil || reason != "" {
			return 0, reason, err
		}
	}
	updated, err := client.PaymentOrder.Update().
		Where(paymentorder.IDEQ(order.ID), paymentorder.StatusIn(statuses...)).
		SetStatus(OrderStatusPaid).SetPaymentTradeNo(id).SetPaidAt(now).ClearFailedAt().ClearFailedReason().Save(ctx)
	if err != nil {
		return 0, "", err
	}
	if updated == 0 {
		return 0, "order_unavailable", nil
	}
	var result sql.Result
	if err := client.Driver().Exec(ctx, `
		UPDATE vietqr_bank_transfers SET status = 'matched', order_id = $2 WHERE id = $1`,
		[]any{id, order.ID}, &result); err != nil {
		return 0, "", err
	}
	operator := payment.TypeVietQR
	detail := fmt.Sprintf("Bank transfer %s, %d VND", id, amount)
	if decision != nil {
		operator = fmt.Sprintf("admin:%d", decision.adminID)
		data, err := json.Marshal(map[string]any{
			"bank_transfer_id": id, "amount_vnd": amount, "original_code": decision.originalCode,
			"order_code": code, "review_note": decision.note,
		})
		if err != nil {
			return 0, "", err
		}
		detail = string(data)
	}
	if _, err := client.PaymentAuditLog.Create().
		SetOrderID(fmt.Sprint(order.ID)).SetAction("ORDER_PAID").SetOperator(operator).
		SetDetail(detail).Save(ctx); err != nil {
		return 0, "", err
	}
	return order.ID, "", nil
}

func checkBankSettlementCapacity(ctx context.Context, client *dbent.Client, order *dbent.PaymentOrder, now time.Time) (string, error) {
	limit := 0.0
	cfg, err := client.Setting.Query().Where(setting.KeyEQ(SettingDailyRechargeLimit)).Only(ctx)
	if err != nil && !dbent.IsNotFound(err) {
		return "", err
	}
	if cfg != nil {
		limit = pcParseFloat(cfg.Value, 0)
	}
	if err := checkDailyPaymentLimit(ctx, client, order.UserID, order.ID, order.Amount, limit, now); err != nil {
		if infraerrors.Reason(err) == "DAILY_LIMIT_EXCEEDED" {
			return "daily_limit_exceeded", nil
		}
		return "", err
	}
	if order.ProviderInstanceID == nil {
		return "provider_unavailable", nil
	}
	instanceID, err := strconv.ParseInt(*order.ProviderInstanceID, 10, 64)
	if err != nil {
		return "provider_unavailable", nil
	}
	available, err := payment.VietQRInstanceHasCapacity(ctx, client, instanceID, order.PayAmount, now, order.ID)
	if err != nil {
		return "", err
	}
	if !available {
		return "provider_capacity_unavailable", nil
	}
	return "", nil
}

func (s *PaymentService) fulfillBankTransfer(ctx context.Context, orderID int64) error {
	if orderID == 0 {
		return nil
	}
	order, err := s.entClient.PaymentOrder.Get(ctx, orderID)
	if err != nil {
		return err
	}
	switch order.Status {
	case OrderStatusPaid, OrderStatusRecharging, OrderStatusFailed:
		return s.executeFulfillment(ctx, orderID)
	default:
		return nil
	}
}

func (s *PaymentService) ListBankTransferReviews(ctx context.Context, page, size int) ([]BankTransferReview, int64, error) {
	var countRows entsql.Rows
	driver := s.entClient.Driver()
	if err := driver.Query(ctx, `SELECT COUNT(*) FROM vietqr_bank_transfers WHERE status = 'pending_review'`, []any{}, &countRows); err != nil {
		return nil, 0, err
	}
	var total int64
	if countRows.Next() {
		if err := countRows.Scan(&total); err != nil {
			_ = countRows.Close()
			return nil, 0, err
		}
	}
	countErr := countRows.Err()
	_ = countRows.Close()
	if countErr != nil {
		return nil, 0, countErr
	}

	var rows entsql.Rows
	if err := driver.Query(ctx, `
		SELECT id, direction, amount, code, balance_ok, occurred_at, reason
		FROM vietqr_bank_transfers WHERE status = 'pending_review'
		ORDER BY received_at DESC, id LIMIT $1 OFFSET $2`, []any{size, (page - 1) * size}, &rows); err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]BankTransferReview, 0)
	for rows.Next() {
		var item BankTransferReview
		if err := rows.Scan(&item.ID, &item.Direction, &item.Amount, &item.Code, &item.BalanceOK, &item.OccurredAt, &item.Reason); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *PaymentService) ReviewBankTransfer(ctx context.Context, id, code string, dismiss bool, adminID int64, note string) error {
	note = strings.TrimSpace(note)
	if adminID <= 0 || note == "" || !utf8.ValidString(note) || utf8.RuneCountInString(note) > 500 || strings.ContainsRune(note, 0) {
		return infraerrors.BadRequest("BANK_TRANSFER_REVIEW_NOTE_REQUIRED", "Enter a review reason of 1 to 500 characters")
	}
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	client := tx.Client()
	var rows entsql.Rows
	query := `SELECT direction, amount, occurred_at, status, COALESCE(order_id, 0), code
		FROM vietqr_bank_transfers WHERE id = $1`
	if client.Driver().Dialect() == dialect.Postgres {
		query += " FOR UPDATE"
	}
	err = client.Driver().Query(ctx, query, []any{id}, &rows)
	if err != nil {
		return err
	}
	var direction, status, originalCode string
	var amount, orderID int64
	var occurredAt time.Time
	if rows.Next() {
		err = rows.Scan(&direction, &amount, &occurredAt, &status, &orderID, &originalCode)
	} else if err = rows.Err(); err == nil {
		err = sql.ErrNoRows
	}
	_ = rows.Close()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return infraerrors.NotFound("NOT_FOUND", "bank transfer not found")
		}
		return err
	}

	switch {
	case status == "matched" && !dismiss:
		// A retry after fulfillment failure can resume the same persisted order.
		order, err := client.PaymentOrder.Get(ctx, orderID)
		if err != nil {
			return err
		}
		if order.OutTradeNo != code {
			return infraerrors.Conflict("INVALID_STATUS", "bank transfer already matched to another order")
		}
	case status == "dismissed" && dismiss:
		return nil
	case status != "pending_review":
		return infraerrors.Conflict("INVALID_STATUS", "bank transfer already reviewed")
	case dismiss:
		var result sql.Result
		err = client.Driver().Exec(ctx, `UPDATE vietqr_bank_transfers SET status = 'dismissed' WHERE id = $1`, []any{id}, &result)
	case direction != "in" || !provider.IsVietQRReference(code):
		return infraerrors.BadRequest("INVALID_INPUT", "an incoming transfer and valid VietQR order code are required")
	default:
		var reason string
		decision := &bankTransferDecision{adminID: adminID, note: note, originalCode: originalCode}
		orderID, reason, err = s.matchBankTransfer(ctx, client, id, code, amount, occurredAt, decision)
		if err == nil && reason != "" {
			return infraerrors.Conflict("BANK_TRANSFER_ORDER_MISMATCH", reason)
		}
	}
	if err != nil {
		return err
	}
	if status == "pending_review" {
		var result sql.Result
		if err := client.Driver().Exec(ctx, `UPDATE vietqr_bank_transfers
			SET reviewed_by = $2, reviewed_at = CURRENT_TIMESTAMP, review_note = $3 WHERE id = $1`,
			[]any{id, adminID, note}, &result); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.fulfillBankTransfer(ctx, orderID)
}
