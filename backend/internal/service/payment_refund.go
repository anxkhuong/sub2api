package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect/sql"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/paymentauditlog"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/ent/paymentproviderinstance"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/servertiming"
	"github.com/google/uuid"
)

// --- Refund Flow ---

var createPaymentProviderFromInstance = provider.CreateProvider

// getOrderProviderInstance looks up the provider instance that processed this order.
// For legacy orders without provider_instance_id, it resolves only when the
// historical instance is uniquely identifiable from the stored order fields.
func (s *PaymentService) getOrderProviderInstance(ctx context.Context, o *dbent.PaymentOrder) (*dbent.PaymentProviderInstance, error) {
	if s == nil || s.entClient == nil || o == nil {
		return nil, nil
	}

	if snapshot := psOrderProviderSnapshot(o); snapshot != nil {
		return s.resolveSnapshotOrderProviderInstance(ctx, o, snapshot)
	}

	instIDStr := strings.TrimSpace(psStringValue(o.ProviderInstanceID))
	if instIDStr == "" {
		return s.resolveUniqueLegacyOrderProviderInstance(ctx, o)
	}

	instID, err := strconv.ParseInt(instIDStr, 10, 64)
	if err != nil {
		return nil, nil
	}
	return s.entClient.PaymentProviderInstance.Get(ctx, instID)
}

// getRefundOrderProviderInstance resolves the provider instance for refund paths.
// Refunds must be pinned to an explicit historical binding, so legacy
// "best-effort" provider guessing is intentionally not allowed here.
func (s *PaymentService) getRefundOrderProviderInstance(ctx context.Context, o *dbent.PaymentOrder) (*dbent.PaymentProviderInstance, error) {
	if s == nil || s.entClient == nil || o == nil {
		return nil, nil
	}

	if snapshot := psOrderProviderSnapshot(o); snapshot != nil {
		return s.resolveSnapshotOrderProviderInstance(ctx, o, snapshot)
	}

	instIDStr := strings.TrimSpace(psStringValue(o.ProviderInstanceID))
	if instIDStr == "" {
		return nil, nil
	}

	instID, err := strconv.ParseInt(instIDStr, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("order %d refund provider instance id is invalid: %s", o.ID, instIDStr)
	}
	inst, err := s.entClient.PaymentProviderInstance.Get(ctx, instID)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, fmt.Errorf("order %d refund provider instance %s is missing", o.ID, instIDStr)
		}
		return nil, err
	}
	return inst, nil
}

func (s *PaymentService) resolveUniqueLegacyOrderProviderInstance(ctx context.Context, o *dbent.PaymentOrder) (*dbent.PaymentProviderInstance, error) {
	paymentType := payment.GetBasePaymentType(strings.TrimSpace(o.PaymentType))
	providerKey := strings.TrimSpace(psStringValue(o.ProviderKey))
	if providerKey != "" {
		instances, err := s.entClient.PaymentProviderInstance.Query().
			Where(paymentproviderinstance.ProviderKeyEQ(providerKey)).
			All(ctx)
		if err != nil {
			return nil, err
		}
		matched := psFilterLegacyOrderProviderInstances(paymentType, instances)
		if len(matched) == 1 {
			return matched[0], nil
		}
		return nil, nil
	}

	if paymentType == "" {
		return nil, nil
	}

	instances, err := s.entClient.PaymentProviderInstance.Query().
		All(ctx)
	if err != nil {
		return nil, err
	}

	matched := psFilterLegacyOrderProviderInstances(paymentType, instances)
	if len(matched) == 1 {
		return matched[0], nil
	}
	return nil, nil
}

func psFilterLegacyOrderProviderInstances(orderPaymentType string, instances []*dbent.PaymentProviderInstance) []*dbent.PaymentProviderInstance {
	if len(instances) == 0 {
		return nil
	}
	if strings.TrimSpace(orderPaymentType) == "" {
		return instances
	}
	var matched []*dbent.PaymentProviderInstance
	for _, inst := range instances {
		if psLegacyOrderMatchesInstance(orderPaymentType, inst) {
			matched = append(matched, inst)
		}
	}
	return matched
}

func psLegacyOrderMatchesInstance(orderPaymentType string, inst *dbent.PaymentProviderInstance) bool {
	if inst == nil {
		return false
	}

	baseType := payment.GetBasePaymentType(strings.TrimSpace(orderPaymentType))
	instanceProviderKey := strings.TrimSpace(inst.ProviderKey)
	if baseType == "" {
		return false
	}

	if baseType == payment.TypeStripe {
		return instanceProviderKey == payment.TypeStripe
	}
	if instanceProviderKey == payment.TypeStripe {
		return false
	}
	if instanceProviderKey == baseType {
		return true
	}
	return payment.InstanceSupportsType(inst.SupportedTypes, baseType)
}

func (s *PaymentService) RequestRefund(ctx context.Context, oid, uid int64, reason string) error {
	o, err := s.validateRefundRequest(ctx, oid, uid)
	if err != nil {
		return err
	}
	u, err := s.userRepo.GetByID(ctx, o.UserID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	if u.Balance < o.Amount {
		return infraerrors.BadRequest("BALANCE_NOT_ENOUGH", "refund amount exceeds balance")
	}
	nr := strings.TrimSpace(reason)
	now := time.Now()
	by := fmt.Sprintf("%d", uid)
	c, err := s.entClient.PaymentOrder.Update().Where(paymentorder.IDEQ(oid), paymentorder.UserIDEQ(uid), paymentorder.StatusEQ(OrderStatusCompleted), paymentorder.OrderTypeEQ(payment.OrderTypeBalance)).SetStatus(OrderStatusRefundRequested).SetRefundRequestedAt(now).SetRefundRequestReason(nr).SetRefundRequestedBy(by).SetRefundAmount(o.Amount).Save(ctx)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	if c == 0 {
		return infraerrors.Conflict("CONFLICT", "order status changed")
	}
	s.writeAuditLog(ctx, oid, "REFUND_REQUESTED", fmt.Sprintf("user:%d", uid), map[string]any{"amount": o.Amount, "reason": nr})
	return nil
}

func (s *PaymentService) validateRefundRequest(ctx context.Context, oid, uid int64) (*dbent.PaymentOrder, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, oid)
	if err != nil {
		return nil, infraerrors.NotFound("NOT_FOUND", "order not found")
	}
	if o.UserID != uid {
		return nil, infraerrors.Forbidden("FORBIDDEN", "no permission")
	}
	if o.OrderType != payment.OrderTypeBalance {
		return nil, infraerrors.BadRequest("INVALID_ORDER_TYPE", "only balance orders can request refund")
	}
	if o.Status != OrderStatusCompleted {
		return nil, infraerrors.BadRequest("INVALID_STATUS", "only completed orders can request refund")
	}
	// Check provider instance allows user refund
	inst, err := s.getRefundOrderProviderInstance(ctx, o)
	if err != nil || inst == nil {
		return nil, infraerrors.Forbidden("USER_REFUND_DISABLED", "refund is not available for this order")
	}
	if !inst.AllowUserRefund {
		return nil, infraerrors.Forbidden("USER_REFUND_DISABLED", "user refund is not enabled for this provider")
	}
	return o, nil
}

func (s *PaymentService) PrepareRefund(ctx context.Context, oid int64, amt float64, reason string, force, deduct bool) (*RefundPlan, *RefundResult, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, oid)
	if err != nil {
		return nil, nil, infraerrors.NotFound("NOT_FOUND", "order not found")
	}
	// REFUND_PENDING 只能通过 QueryAndFinalizeRefund 收敛：重新发起会重复扣减并向网关重复退款。
	ok := []string{OrderStatusCompleted, OrderStatusRefundRequested, OrderStatusRefundFailed}
	if !psSliceContains(ok, o.Status) {
		return nil, nil, infraerrors.BadRequest("INVALID_STATUS", "order status does not allow refund")
	}
	// Check provider instance allows admin refund
	inst, instErr := s.getRefundOrderProviderInstance(ctx, o)
	if instErr != nil {
		slog.Warn("refund: provider instance lookup failed", "orderID", oid, "error", instErr)
		return nil, nil, infraerrors.InternalServer("PROVIDER_LOOKUP_FAILED", "failed to look up payment provider for this order")
	}
	if inst == nil {
		// Legacy order without provider_instance_id — block refund
		return nil, nil, infraerrors.Forbidden("REFUND_DISABLED", "refund is not available for this order")
	}
	if !inst.RefundEnabled {
		return nil, nil, infraerrors.Forbidden("REFUND_DISABLED", "refund is not enabled for this provider")
	}
	if math.IsNaN(amt) || math.IsInf(amt, 0) {
		return nil, nil, infraerrors.BadRequest("INVALID_AMOUNT", "invalid refund amount")
	}
	if amt <= 0 {
		amt = o.Amount
	}
	orderCurrency := PaymentOrderCurrency(o)
	if paymentAmountExceedsByMoreThanTolerance(amt, o.Amount, orderCurrency) {
		return nil, nil, infraerrors.BadRequest("REFUND_AMOUNT_EXCEEDED", "refund amount exceeds recharge")
	}
	ga := calculateGatewayRefundAmount(o.Amount, o.PayAmount, amt, orderCurrency)
	rr := strings.TrimSpace(reason)
	if rr == "" && o.RefundRequestReason != nil {
		rr = *o.RefundRequestReason
	}
	if rr == "" {
		rr = fmt.Sprintf("refund order:%d", o.ID)
	}
	p := &RefundPlan{OrderID: oid, Order: o, RefundAmount: amt, GatewayAmount: ga, Reason: rr, Force: force, DeductBalance: deduct, DeductionType: payment.DeductionTypeNone}
	if deduct {
		if er := s.prepDeduct(ctx, o, p, force); er != nil {
			return nil, er, nil
		}
	}
	return p, nil, nil
}

func (s *PaymentService) prepDeduct(ctx context.Context, o *dbent.PaymentOrder, p *RefundPlan, force bool) *RefundResult {
	if o.OrderType == payment.OrderTypeSubscription {
		p.DeductionType = payment.DeductionTypeSubscription
		if o.SubscriptionGroupID != nil && o.SubscriptionDays != nil {
			p.SubDaysToDeduct = *o.SubscriptionDays
			sub, err := s.subscriptionSvc.GetActiveSubscription(ctx, o.UserID, *o.SubscriptionGroupID)
			if err == nil && sub != nil {
				p.SubscriptionID = sub.ID
			} else if !force {
				return &RefundResult{Success: false, Warning: "cannot find active subscription for deduction, use force", RequireForce: true}
			}
		}
		return nil
	}
	u, err := s.userRepo.GetByID(ctx, o.UserID)
	if err != nil {
		if !force {
			return &RefundResult{Success: false, Warning: "cannot fetch user balance, use force", RequireForce: true}
		}
		return nil
	}
	p.DeductionType = payment.DeductionTypeBalance
	if u.Balance < p.RefundAmount && !force {
		return &RefundResult{Success: false, Warning: "user balance is insufficient for deduction, use force", RequireForce: true}
	}
	p.BalanceToDeduct = math.Max(0, math.Min(p.RefundAmount, u.Balance))
	return nil
}

type availableBalanceDeductor interface {
	DeductAvailableBalance(ctx context.Context, id int64, amount float64) (float64, error)
}

func (s *PaymentService) deductAvailableBalance(ctx context.Context, userID int64, amount float64) (float64, error) {
	repo, ok := s.userRepo.(availableBalanceDeductor)
	if !ok {
		return 0, errors.New("user repository does not support available balance deduction")
	}
	return repo.DeductAvailableBalance(ctx, userID, amount)
}

// invalidateRefundBalanceCache 退款扣减或归还余额后失效计费缓存，否则网关在缓存 TTL 内仍按旧余额放行。
func (s *PaymentService) invalidateRefundBalanceCache(ctx context.Context, userID int64) {
	if s.redeemService == nil {
		return
	}
	s.redeemService.invalidateRedeemCaches(ctx, userID, &RedeemCode{Type: RedeemTypeBalance})
}

const (
	refundDispatchTimeout = 45 * time.Second
	refundDispatchGrace   = 2 * time.Minute
	refundAttemptAction   = "REFUND_ATTEMPT_"
	refundReceiptAction   = "REFUND_RECEIPT_"
)

func (s *PaymentService) ExecuteRefund(ctx context.Context, p *RefundPlan) (*RefundResult, error) {
	prov, err := s.getRefundProvider(ctx, p.Order)
	if err != nil {
		return nil, err
	}
	if err := validateProviderSnapshotMetadata(p.Order, prov.ProviderKey(), providerMerchantIdentityMetadata(prov)); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Order.PaymentTradeNo) == "" &&
		(prov.ProviderKey() != payment.TypeEasyPay || strings.TrimSpace(p.Order.OutTradeNo) == "") {
		return nil, infraerrors.Conflict("REFUND_TRADE_ID_REQUIRED", "A verified payment reference is required to refund this order")
	}

	p.attemptID = strings.ReplaceAll(uuid.NewString(), "-", "")
	detail, err := s.holdRefund(ctx, p)
	if err != nil {
		if infraerrors.Reason(err) == "BALANCE_NOT_ENOUGH" {
			return &RefundResult{Warning: "user balance decreased before the refund was reserved, use force", RequireForce: true}, nil
		}
		return nil, err
	}

	dispatchCtx, cancel := context.WithDeadline(ctx, detail.StartedAt.Add(refundDispatchTimeout))
	defer cancel()
	finish := servertiming.ObserveDependency(dispatchCtx, "payment")
	resp, err := prov.Refund(dispatchCtx, payment.RefundRequest{
		TradeNo: p.Order.PaymentTradeNo, OrderID: p.Order.OutTradeNo,
		Amount: detail.GatewayAmount, Reason: p.Reason, AttemptID: p.attemptID,
	})
	finish()

	// Only an explicit outcome is final. A lost response may mean the provider
	// already moved the money. Keep the hold and never resend this attempt.
	if resp == nil || !isKnownRefundStatus(resp.Status) {
		slog.Warn("refund outcome unknown; awaiting reconciliation", "orderID", p.OrderID, "error", err)
		return &RefundResult{Warning: "gateway refund is pending confirmation"}, nil
	}
	detail.RefundID = strings.TrimSpace(resp.RefundID)
	detail.ProviderStatus = strings.TrimSpace(resp.Status)
	resultCtx, cancelResult := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelResult()
	if err := createPaymentAuditLogTx(resultCtx, s.entClient, p.OrderID, refundReceiptAction+p.attemptID, detail); err != nil {
		return nil, err
	}
	return s.completeRecordedRefund(resultCtx, p, detail.ProviderStatus)
}

func (s *PaymentService) holdRefund(ctx context.Context, p *RefundPlan) (refundPendingAuditDetail, error) {
	var detail refundPendingAuditDetail
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return detail, err
	}
	defer func() { _ = tx.Rollback() }()
	txCtx := dbent.NewTxContext(ctx, tx)

	count, err := tx.PaymentOrder.Update().
		Where(paymentorder.IDEQ(p.OrderID), paymentorder.StatusIn(OrderStatusCompleted, OrderStatusRefundRequested, OrderStatusRefundFailed)).
		SetStatus(OrderStatusRefundPending).SetRefundAmount(p.RefundAmount).SetRefundReason(p.Reason).
		SetForceRefund(p.Force).ClearRefundAt().ClearFailedAt().ClearFailedReason().Save(txCtx)
	if err != nil {
		return detail, err
	}
	if count == 0 {
		return detail, infraerrors.Conflict("CONFLICT", "order status changed")
	}

	previousHold, err := tx.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(strconv.FormatInt(p.OrderID, 10)), paymentauditlog.ActionEQ("REFUND_ROLLBACK_FAILED")).
		Exist(txCtx)
	if err != nil {
		return detail, err
	}
	if previousHold {
		return detail, infraerrors.Conflict("REFUND_REVIEW_REQUIRED", "Reconcile the prior refund deduction before starting another refund")
	}

	if p.DeductionType == payment.DeductionTypeBalance {
		p.deductionHeld = true
		if p.BalanceToDeduct > 0 {
			actual, err := s.deductAvailableBalance(txCtx, p.Order.UserID, p.BalanceToDeduct)
			if err != nil {
				return detail, err
			}
			if !p.Force && actual < p.BalanceToDeduct {
				return detail, infraerrors.Conflict("BALANCE_NOT_ENOUGH", "User balance decreased before the refund was reserved")
			}
			p.BalanceToDeduct = actual
		}
	}

	detail = refundPendingAuditDetail{
		AttemptID: p.attemptID, StartedAt: time.Now(), RefundAmount: p.RefundAmount,
		GatewayAmount: formatGatewayRefundAmount(p.GatewayAmount, p.Order),
		Reason:        p.Reason, Force: p.Force, DeductionHeld: p.deductionHeld,
		DeductionType: p.DeductionType, BalanceDeducted: p.BalanceToDeduct,
		SubDaysDeducted: p.SubDaysToDeduct, SubscriptionID: p.SubscriptionID,
	}
	if err := createPaymentAuditLogTx(txCtx, tx.Client(), p.OrderID, refundAttemptAction+p.attemptID, detail); err != nil {
		return detail, err
	}
	if err := tx.Commit(); err != nil {
		return detail, err
	}
	if p.deductionHeld && p.BalanceToDeduct > 0 {
		s.invalidateRefundBalanceCache(ctx, p.Order.UserID)
	}
	return detail, nil
}

func isKnownRefundStatus(status string) bool {
	switch strings.TrimSpace(status) {
	case payment.ProviderStatusSuccess, payment.ProviderStatusRefunded, payment.ProviderStatusFailed, payment.ProviderStatusPending:
		return true
	default:
		return false
	}
}

func formatGatewayRefundAmount(amount float64, order *dbent.PaymentOrder) string {
	return payment.FormatAmountForCurrency(amount, PaymentOrderCurrency(order))
}

func validateRefundProviderResponse(resp *payment.RefundResponse) error {
	if resp == nil {
		return fmt.Errorf("payment refund response missing")
	}
	status := strings.TrimSpace(resp.Status)
	switch status {
	case payment.ProviderStatusSuccess, payment.ProviderStatusRefunded, payment.ProviderStatusPending:
		return nil
	case payment.ProviderStatusFailed:
		return fmt.Errorf("payment refund failed: status %s", status)
	default:
		return fmt.Errorf("payment refund returned unknown status: %s", status)
	}
}

func (s *PaymentService) QueryAndFinalizeRefund(ctx context.Context, oid int64) (*RefundResult, error) {
	o, err := s.entClient.PaymentOrder.Get(ctx, oid)
	if err != nil {
		return nil, infraerrors.NotFound("NOT_FOUND", "order not found")
	}
	if o.Status == OrderStatusRefunding {
		return nil, infraerrors.Conflict("REFUND_REVIEW_REQUIRED", "A legacy refund has no durable deduction record; reconcile the provider and balance history manually")
	}
	if o.Status != OrderStatusRefundPending {
		return nil, infraerrors.BadRequest("INVALID_STATUS", "only pending refunds can be finalized")
	}

	detail, err := s.latestRefundPendingDetail(ctx, oid)
	if err != nil {
		return nil, err
	}
	plan, err := s.restoreRefundPlan(ctx, o, detail)
	if err != nil {
		return nil, err
	}
	if detail.ProviderStatus != "" && detail.ProviderStatus != payment.ProviderStatusPending {
		return s.completeRecordedRefund(ctx, plan, detail.ProviderStatus)
	}
	if detail.AttemptID != "" && time.Since(detail.StartedAt) < refundDispatchGrace && detail.RefundID == "" {
		return &RefundResult{Warning: "gateway refund is pending confirmation"}, nil
	}

	prov, err := s.getRefundProvider(ctx, o)
	if err != nil {
		return nil, err
	}
	if err := validateProviderSnapshotMetadata(o, prov.ProviderKey(), providerMerchantIdentityMetadata(prov)); err != nil {
		return nil, err
	}
	queryProvider, ok := prov.(payment.RefundQueryProvider)
	if !ok {
		return nil, infraerrors.BadRequest("REFUND_QUERY_UNSUPPORTED", "This provider requires manual refund reconciliation")
	}
	gatewayAmount := detail.GatewayAmount
	if gatewayAmount == "" {
		gatewayAmount = formatGatewayRefundAmount(plan.GatewayAmount, o)
	}
	finish := servertiming.ObserveDependency(ctx, "payment")
	resp, err := queryProvider.QueryRefund(ctx, payment.RefundQueryRequest{
		TradeNo: o.PaymentTradeNo, OrderID: o.OutTradeNo, RefundID: detail.RefundID,
		Amount: gatewayAmount, RequestedAt: detail.requestedAt, AttemptID: detail.AttemptID,
	})
	finish()
	if err != nil {
		return nil, fmt.Errorf("query refund: %w", err)
	}
	if resp == nil {
		return nil, errors.New("provider refund query returned no outcome")
	}
	return s.completeRecordedRefund(ctx, plan, resp.Status)
}

func (s *PaymentService) restoreRefundPlan(ctx context.Context, o *dbent.PaymentOrder, detail refundPendingAuditDetail) (*RefundPlan, error) {
	plan := s.refundFinalizePlan(o)
	switch {
	case detail.AttemptID != "":
		plan.attemptID = detail.AttemptID
		plan.deductionHeld = detail.DeductionHeld
		plan.DeductionType = detail.DeductionType
		plan.BalanceToDeduct = detail.BalanceDeducted
		plan.SubDaysToDeduct = detail.SubDaysDeducted
		plan.SubscriptionID = detail.SubscriptionID
	case detail.DeductionHeld:
		detail.applyTo(plan)
	case !detail.DeductionRollbackOK:
		plan.BalanceToDeduct = 0
		plan.SubDaysToDeduct = 0
	case o.OrderType == payment.OrderTypeSubscription:
		if early := s.prepDeduct(ctx, o, plan, true); early != nil {
			return nil, fmt.Errorf("prepare subscription refund reconciliation: %s", early.Warning)
		}
	}
	return plan, nil
}

// RecoverPendingRefunds queries durable attempts without reissuing the refund.
func (s *PaymentService) RecoverPendingRefunds(ctx context.Context) error {
	cutoff := time.Now().Add(-refundDispatchGrace)
	orders, err := s.entClient.PaymentOrder.Query().
		Where(paymentorder.StatusEQ(OrderStatusRefundPending), paymentorder.UpdatedAtLT(cutoff)).
		Order(paymentorder.ByUpdatedAt(), paymentorder.ByID()).Limit(20).All(ctx)
	if err != nil {
		return err
	}
	var failures error
	for _, order := range orders {
		if ctx.Err() != nil {
			return errors.Join(failures, ctx.Err())
		}
		detail, err := s.latestRefundPendingDetail(ctx, order.ID)
		if err == nil && (detail.AttemptID != "" || detail.RefundID != "") {
			queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			_, err = s.QueryAndFinalizeRefund(queryCtx, order.ID)
			cancel()
		}
		if err != nil && infraerrors.Reason(err) != "REFUND_QUERY_UNSUPPORTED" {
			failures = errors.Join(failures, fmt.Errorf("refund order %d: %w", order.ID, err))
		}
		// Move still-pending orders to the end of the queue without touching a
		// concurrent attempt or a terminal order.
		_, err = s.entClient.PaymentOrder.Update().
			Where(paymentorder.IDEQ(order.ID), paymentorder.StatusEQ(OrderStatusRefundPending), paymentorder.UpdatedAtEQ(order.UpdatedAt)).
			SetUpdatedAt(time.Now()).Save(ctx)
		if err != nil {
			return errors.Join(failures, err)
		}
	}
	return failures
}

func (s *PaymentService) completeRecordedRefund(ctx context.Context, plan *RefundPlan, status string) (*RefundResult, error) {
	switch strings.TrimSpace(status) {
	case payment.ProviderStatusSuccess, payment.ProviderStatusRefunded:
		return s.finalizePendingRefundSuccess(ctx, plan)
	case payment.ProviderStatusFailed:
		return s.finalizeRefundFailed(ctx, plan, errors.New("provider confirmed the refund failed"))
	case payment.ProviderStatusPending:
		return &RefundResult{Warning: "gateway refund is still pending confirmation"}, nil
	default:
		return nil, fmt.Errorf("provider refund outcome is unknown: %q", status)
	}
}

type refundManualReview struct {
	AdminID   int64  `json:"admin_id"`
	Status    string `json:"status"`
	Reference string `json:"reference,omitempty"`
	Reason    string `json:"reason"`
}

// ConfirmRefundOutcome closes an ambiguous attempt after an administrator has
// verified the original request in the provider's records.
func (s *PaymentService) ConfirmRefundOutcome(ctx context.Context, oid, adminID int64, status, reference, reason string) (*RefundResult, error) {
	status, reference, reason = strings.TrimSpace(status), strings.TrimSpace(reference), strings.TrimSpace(reason)
	if adminID <= 0 || (status != payment.ProviderStatusSuccess && status != payment.ProviderStatusFailed) ||
		(status == payment.ProviderStatusSuccess && reference == "") || reason == "" ||
		len(reference) > 128 || utf8.RuneCountInString(reason) > 500 || strings.ContainsRune(reason+reference, 0) {
		return nil, infraerrors.BadRequest("REFUND_REVIEW_INVALID", "Provide the verified refund outcome, a reason, and the provider reference for a successful refund")
	}
	o, err := s.entClient.PaymentOrder.Get(ctx, oid)
	if err != nil {
		return nil, err
	}
	if o.Status != OrderStatusRefundPending {
		return nil, infraerrors.Conflict("INVALID_STATUS", "Only pending refunds with a recorded deduction can be resolved here")
	}
	detail, err := s.latestRefundPendingDetail(ctx, oid)
	if err != nil {
		return nil, err
	}
	if detail.AttemptID == "" && !detail.DeductionHeld {
		return nil, infraerrors.Conflict("REFUND_REVIEW_REQUIRED", "No durable deduction record is available for this refund")
	}
	if detail.AttemptID != "" && time.Since(detail.StartedAt) < refundDispatchGrace {
		return nil, infraerrors.Conflict("REFUND_STILL_PROCESSING", "Wait for the original provider request to finish before manually recording the outcome")
	}
	if detail.ProviderStatus != "" && detail.ProviderStatus != payment.ProviderStatusPending &&
		detail.ProviderStatus != status && !(detail.ProviderStatus == payment.ProviderStatusRefunded && status == payment.ProviderStatusSuccess) {
		return nil, infraerrors.Conflict("REFUND_REVIEW_INVALID", "The recorded provider response has a different outcome")
	}
	plan, err := s.restoreRefundPlan(ctx, o, detail)
	if err != nil {
		return nil, err
	}
	plan.manualReview = &refundManualReview{AdminID: adminID, Status: status, Reference: reference, Reason: reason}
	return s.completeRecordedRefund(ctx, plan, status)
}

func recordManualRefundReview(ctx context.Context, client *dbent.Client, p *RefundPlan) error {
	if p.manualReview == nil {
		return nil
	}
	return createPaymentAuditLogTx(ctx, client, p.OrderID, "REFUND_REVIEW_"+p.attemptID, p.manualReview)
}

func (s *PaymentService) finalizePendingRefundSuccess(ctx context.Context, p *RefundPlan) (_ *RefundResult, err error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin refund finalization: %w", err)
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()
	txCtx := dbent.NewTxContext(ctx, tx)

	claimed, err := tx.PaymentOrder.Update().
		Where(paymentorder.IDEQ(p.OrderID), paymentorder.StatusEQ(OrderStatusRefundPending)).
		SetStatus(OrderStatusRefunding).
		Save(txCtx)
	if err != nil {
		return nil, fmt.Errorf("claim pending refund: %w", err)
	}
	if claimed == 0 {
		return nil, infraerrors.Conflict("CONFLICT", "order status changed")
	}

	if err := checkCurrentRefundAttempt(txCtx, tx.Client(), p); err != nil {
		return nil, err
	}

	if err := s.applyRefundFinalDeduction(txCtx, p); err != nil {
		return nil, err
	}
	result, err := s.markRefundOkTx(txCtx, tx.Client(), p)
	if err != nil {
		return nil, err
	}
	if err := recordManualRefundReview(txCtx, tx.Client(), p); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit refund finalization: %w", err)
	}
	if !p.deductionHeld && p.DeductionType == payment.DeductionTypeBalance && p.BalanceToDeduct > 0 {
		s.invalidateRefundBalanceCache(ctx, p.Order.UserID)
	}
	return result, nil
}

func (s *PaymentService) refundFinalizePlan(o *dbent.PaymentOrder) *RefundPlan {
	refundAmount := o.RefundAmount
	reason := strings.TrimSpace(psStringValue(o.RefundReason))
	if reason == "" {
		reason = fmt.Sprintf("refund order:%d", o.ID)
	}
	return &RefundPlan{
		OrderID:       o.ID,
		Order:         o,
		RefundAmount:  refundAmount,
		GatewayAmount: calculateGatewayRefundAmount(o.Amount, o.PayAmount, refundAmount, PaymentOrderCurrency(o)),
		Reason:        reason,
		Force:         o.ForceRefund,
		DeductBalance: true,
		DeductionType: payment.DeductionTypeBalance,
		BalanceToDeduct: func() float64 {
			if o.OrderType == payment.OrderTypeBalance {
				return refundAmount
			}
			return 0
		}(),
	}
}

func (s *PaymentService) applyRefundFinalDeduction(ctx context.Context, p *RefundPlan) error {
	if p.deductionHeld {
		// 进入 pending 时扣减已保留，终态成功无需再扣。
		return nil
	}
	if p.DeductionType == payment.DeductionTypeBalance && p.BalanceToDeduct > 0 {
		deducted, err := s.deductAvailableBalance(ctx, p.Order.UserID, p.BalanceToDeduct)
		if err != nil {
			return fmt.Errorf("deduction: %w", err)
		}
		p.BalanceToDeduct = deducted
	}
	if p.DeductionType == payment.DeductionTypeSubscription && p.SubDaysToDeduct > 0 && p.SubscriptionID > 0 {
		if _, err := s.subscriptionSvc.ExtendSubscription(ctx, p.SubscriptionID, -p.SubDaysToDeduct); err != nil {
			if infraerrors.Reason(err) == "CANNOT_SHORTEN_EXPIRED" {
				return nil
			}
			if errors.Is(err, ErrAdjustWouldExpire) {
				if revokeErr := s.subscriptionSvc.RevokeSubscription(ctx, p.SubscriptionID); revokeErr != nil {
					return fmt.Errorf("revoke subscription: %w", revokeErr)
				}
			} else {
				return fmt.Errorf("deduct subscription days: %w", err)
			}
		}
	}
	return nil
}

// finalizeRefundFailed 将 REFUND_PENDING 收敛为 REFUND_FAILED，并归还进入 pending 时保留的扣减。
// 认领状态、归还扣减与审计在同一事务内完成：两者分开提交时，进程在中间退出会留下
// 已失败但扣减未归还、且没有 REFUND_ROLLBACK_FAILED 标记的订单，重试退款会再扣一次。
func (s *PaymentService) finalizeRefundFailed(ctx context.Context, p *RefundPlan, gErr error) (*RefundResult, error) {
	warning := "gateway refund failed: " + psErrMsg(gErr)
	returnErr, err := s.finalizeRefundFailedTx(ctx, p, gErr, nil)
	if err != nil {
		return nil, err
	}
	if returnErr == nil {
		if p.deductionHeld && p.DeductionType == payment.DeductionTypeBalance && p.BalanceToDeduct > 0 {
			s.invalidateRefundBalanceCache(ctx, p.Order.UserID)
		}
		return &RefundResult{Success: false, Warning: warning}, nil
	}
	if p.attemptID != "" {
		return nil, fmt.Errorf("refund deduction is still held and can be reconciled again: %w", returnErr)
	}

	// Older refunds lack an attempt ID. Record the outstanding deduction
	// and block another refund until the balance has been reconciled.
	slog.Error("[CRITICAL] refund failed but held deduction could not be returned", "orderID", p.OrderID, "error", returnErr)
	if _, err := s.finalizeRefundFailedTx(ctx, p, gErr, returnErr); err != nil {
		return nil, err
	}
	return &RefundResult{Success: false, Warning: warning + "; refund deduction rollback failed"}, nil
}

// finalizeRefundFailedTx 在单个事务内认领 REFUND_PENDING → REFUND_FAILED。rollbackErr 为 nil 时同事务
// 归还保留的扣减，归还失败则回滚整个事务并通过 returnErr 返回；rollbackErr 非 nil 时不再归还，
// 改为同事务记录 REFUND_ROLLBACK_FAILED。
func (s *PaymentService) finalizeRefundFailedTx(ctx context.Context, p *RefundPlan, gErr, rollbackErr error) (returnErr error, err error) {
	tx, err := s.entClient.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin refund failure finalization: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	txCtx := dbent.NewTxContext(ctx, tx)

	claimed, err := tx.PaymentOrder.Update().
		Where(paymentorder.IDEQ(p.OrderID), paymentorder.StatusEQ(OrderStatusRefundPending)).
		SetStatus(OrderStatusRefundFailed).
		SetFailedAt(time.Now()).
		SetFailedReason(psErrMsg(gErr)).
		Save(txCtx)
	if err != nil {
		return nil, fmt.Errorf("mark refund failed: %w", err)
	}
	if claimed == 0 {
		return nil, infraerrors.Conflict("CONFLICT", "order status changed")
	}

	if err := checkCurrentRefundAttempt(txCtx, tx.Client(), p); err != nil {
		return nil, err
	}

	if p.deductionHeld && rollbackErr == nil {
		if err := s.returnHeldRefundDeduction(txCtx, p); err != nil {
			return err, nil
		}
	}
	if rollbackErr != nil {
		if err := createPaymentAuditLogTx(txCtx, tx.Client(), p.OrderID, "REFUND_ROLLBACK_FAILED", map[string]any{
			"gatewayError":    psErrMsg(gErr),
			"rollbackError":   psErrMsg(rollbackErr),
			"balanceDeducted": p.BalanceToDeduct,
			"subDaysDeducted": p.SubDaysToDeduct,
		}); err != nil {
			return nil, err
		}
	}
	action := "REFUND_FAILED"
	if p.attemptID != "" {
		action += "_" + p.attemptID
	}
	if err := createPaymentAuditLogTx(txCtx, tx.Client(), p.OrderID, action, map[string]any{"detail": psErrMsg(gErr)}); err != nil {
		return nil, err
	}
	if err := recordManualRefundReview(txCtx, tx.Client(), p); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit refund failure finalization: %w", err)
	}
	committed = true
	return nil, nil
}

// returnHeldRefundDeduction 归还进入 REFUND_PENDING 时保留的扣减；ctx 携带事务时随事务提交或回滚。
func (s *PaymentService) returnHeldRefundDeduction(ctx context.Context, p *RefundPlan) error {
	if p.DeductionType == payment.DeductionTypeBalance && p.BalanceToDeduct > 0 {
		if err := s.userRepo.UpdateBalance(ctx, p.Order.UserID, p.BalanceToDeduct); err != nil {
			return fmt.Errorf("return held balance deduction: %w", err)
		}
	}
	if p.DeductionType == payment.DeductionTypeSubscription && p.SubDaysToDeduct > 0 && p.SubscriptionID > 0 {
		if _, err := s.subscriptionSvc.ExtendSubscription(ctx, p.SubscriptionID, p.SubDaysToDeduct); err != nil {
			return fmt.Errorf("return held subscription deduction: %w", err)
		}
	}
	return nil
}

func createPaymentAuditLogTx(ctx context.Context, client *dbent.Client, oid int64, action string, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("marshal %s audit: %w", action, err)
	}
	if _, err := client.PaymentAuditLog.Create().
		SetOrderID(strconv.FormatInt(oid, 10)).
		SetAction(action).
		SetDetail(string(raw)).
		SetOperator("admin").
		Save(ctx); err != nil {
		return fmt.Errorf("write %s audit: %w", action, err)
	}
	return nil
}

// refundPendingAuditDetail 记录在 REFUND_PENDING 审计日志中。DeductionHeld 为 true 表示
// 进入 pending 时扣减被保留；旧记录没有该字段，扣减已在 pending 时归还（DeductionRollbackOK）。
type refundPendingAuditDetail struct {
	AttemptID           string    `json:"attemptID,omitempty"`
	StartedAt           time.Time `json:"startedAt,omitempty"`
	ProviderStatus      string    `json:"providerStatus,omitempty"`
	RefundID            string    `json:"refundID"`
	RefundAmount        float64   `json:"refundAmount"`
	GatewayAmount       string    `json:"gatewayAmount,omitempty"`
	Reason              string    `json:"reason"`
	Force               bool      `json:"force"`
	DeductionRollbackOK bool      `json:"deductionRollbackOK,omitempty"`
	DeductionHeld       bool      `json:"deductionHeld,omitempty"`
	DeductionType       string    `json:"deductionType,omitempty"`
	BalanceDeducted     float64   `json:"balanceDeducted"`
	SubDaysDeducted     int       `json:"subDaysDeducted"`
	SubscriptionID      int64     `json:"subscriptionID,omitempty"`
	// requestedAt 取自审计记录的创建时间，不参与序列化。
	requestedAt time.Time
}

func (d refundPendingAuditDetail) applyTo(p *RefundPlan) {
	p.deductionHeld = true
	p.DeductionType = d.DeductionType
	if p.DeductionType == "" {
		p.DeductionType = payment.DeductionTypeNone
	}
	p.BalanceToDeduct = d.BalanceDeducted
	p.SubDaysToDeduct = d.SubDaysDeducted
	p.SubscriptionID = d.SubscriptionID
}

// latestRefundPendingDetail reads the latest attempt and its receipt.
// Older pending refunds use the legacy REFUND_PENDING audit entry.
func (s *PaymentService) latestRefundPendingDetail(ctx context.Context, oid int64) (refundPendingAuditDetail, error) {
	return latestRefundPendingDetail(ctx, s.entClient, oid)
}

func latestRefundPendingDetail(ctx context.Context, client *dbent.Client, oid int64) (refundPendingAuditDetail, error) {
	detail := refundPendingAuditDetail{DeductionRollbackOK: true}
	orderID := strconv.FormatInt(oid, 10)
	logEntry, err := client.PaymentAuditLog.Query().
		Where(paymentauditlog.OrderIDEQ(orderID),
			paymentauditlog.Or(paymentauditlog.ActionEQ("REFUND_PENDING"),
				paymentauditlog.ActionHasPrefix(refundAttemptAction))).
		Order(paymentauditlog.ByCreatedAt(sql.OrderDesc()), paymentauditlog.ByID(sql.OrderDesc())).
		First(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return detail, nil
		}
		return refundPendingAuditDetail{}, fmt.Errorf("load refund pending audit: %w", err)
	}
	if err := json.Unmarshal([]byte(logEntry.Detail), &detail); err != nil {
		return refundPendingAuditDetail{}, fmt.Errorf("parse refund pending audit: %w", err)
	}
	if detail.AttemptID != "" {
		receipt, err := client.PaymentAuditLog.Query().Where(paymentauditlog.OrderIDEQ(orderID),
			paymentauditlog.ActionEQ(refundReceiptAction+detail.AttemptID)).Only(ctx)
		if err == nil {
			if err := json.Unmarshal([]byte(receipt.Detail), &detail); err != nil {
				return refundPendingAuditDetail{}, fmt.Errorf("parse refund receipt: %w", err)
			}
		} else if !dbent.IsNotFound(err) {
			return refundPendingAuditDetail{}, fmt.Errorf("load refund receipt: %w", err)
		}
	}
	detail.RefundID = strings.TrimSpace(detail.RefundID)
	detail.requestedAt = logEntry.CreatedAt
	if !detail.StartedAt.IsZero() {
		detail.requestedAt = detail.StartedAt
	}
	return detail, nil
}

// A delayed query result from a prior attempt must not finalize a later one.
func checkCurrentRefundAttempt(ctx context.Context, client *dbent.Client, plan *RefundPlan) error {
	detail, err := latestRefundPendingDetail(ctx, client, plan.OrderID)
	if err != nil {
		return err
	}
	if detail.AttemptID != plan.attemptID {
		return infraerrors.Conflict("CONFLICT", "refund attempt changed")
	}
	return nil
}

// getRefundProvider creates a provider using the order's original instance config.
// Delegates to getOrderProvider which handles instance lookup and fallback.
func (s *PaymentService) getRefundProvider(ctx context.Context, o *dbent.PaymentOrder) (payment.Provider, error) {
	inst, err := s.getRefundOrderProviderInstance(ctx, o)
	if err != nil {
		return nil, err
	}
	if inst == nil {
		return nil, fmt.Errorf("refund provider instance is unavailable for order %d", o.ID)
	}
	return s.createProviderFromInstance(ctx, inst)
}

func (s *PaymentService) markRefundOkTx(ctx context.Context, client *dbent.Client, p *RefundPlan) (*RefundResult, error) {
	fs := OrderStatusRefunded
	if p.RefundAmount < p.Order.Amount {
		fs = OrderStatusPartiallyRefunded
	}
	now := time.Now()
	_, err := client.PaymentOrder.UpdateOneID(p.OrderID).SetStatus(fs).SetRefundAmount(p.RefundAmount).SetRefundReason(p.Reason).SetRefundAt(now).SetForceRefund(p.Force).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("mark refund: %w", err)
	}
	detail, err := json.Marshal(map[string]any{"refundAmount": p.RefundAmount, "reason": p.Reason, "balanceDeducted": p.BalanceToDeduct, "force": p.Force})
	if err != nil {
		return nil, fmt.Errorf("marshal refund audit: %w", err)
	}
	if _, err := client.PaymentAuditLog.Create().
		SetOrderID(strconv.FormatInt(p.OrderID, 10)).
		SetAction("REFUND_SUCCESS").
		SetDetail(string(detail)).
		SetOperator("admin").
		Save(ctx); err != nil {
		return nil, fmt.Errorf("write refund audit: %w", err)
	}
	return &RefundResult{Success: true, BalanceDeducted: p.BalanceToDeduct, SubDaysDeducted: p.SubDaysToDeduct}, nil
}
