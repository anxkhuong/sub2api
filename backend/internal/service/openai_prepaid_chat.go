package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

const (
	GatewayTraceHeader   = "X-Gateway-Trace-ID"
	BillingRequestHeader = "X-Billing-Request-ID"
)

type prepaidChatContextKey struct{}

type prepaidChat struct {
	key                PrepaidUsageKey
	usage              OpenAIRecordUsageInput
	maxTokens          int
	committed          bool
	upstreamRequestID  string
	billingModel       string
	gatewayTraceID     string
	publicModelAlias   string
	streamIncludeUsage bool
	streamCtx          context.Context
	firstOutputTimer   *time.Timer
	previous           *PrepaidChatFailover
	attempt            PrepaidUsageAttempt
}

// PrepaidChatFailover is issued only by a private attempt that accepted a hold
// and failed before writing to the client. It authorizes moving that hold once.
type PrepaidChatFailover struct {
	key     PrepaidUsageKey
	traceID string
	attempt PrepaidUsageAttempt
	cause   *UpstreamFailoverError
}

func (e *PrepaidChatFailover) Error() string { return e.cause.Error() }
func (e *PrepaidChatFailover) Unwrap() error { return e.cause }

// NormalizeProviderTraceID keeps opaque identifiers bounded and safe for logs.
func NormalizeProviderTraceID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) > maxUsageUpstreamRequestIDLen || strings.ContainsFunc(id, func(r rune) bool {
		return r < 33 || r > 126
	}) {
		return ""
	}
	return id
}

func prepaidChatFromContext(ctx context.Context) *prepaidChat {
	if ctx == nil {
		return nil
	}
	request, _ := ctx.Value(prepaidChatContextKey{}).(*prepaidChat)
	return request
}

// CheckPrepaidChatRetry runs before scheduling or balance checks. Only staged
// usage is recoverable; a held request is never sent to a provider again.
func (s *OpenAIGatewayService) CheckPrepaidChatRetry(ctx context.Context, key PrepaidUsageKey, userID int64) error {
	repo, ok := s.usageBillingRepo.(PrepaidUsageRepository)
	if !ok {
		return ErrPrepaidUsageUnavailable
	}
	state, err := repo.GetPrepaidUsageState(ctx, key)
	if err != nil {
		return err
	}
	if state == "" {
		return nil
	}
	if state == PrepaidUsageReady {
		settleCtx, cancel := detachedBillingContext(ctx)
		defer cancel()
		if _, err := repo.SettlePrepaidUsage(settleCtx, key); err != nil {
			return err
		}
		s.invalidatePrepaidBalance(settleCtx, userID)
		if s.billingCacheService != nil {
			_ = s.billingCacheService.InvalidateAPIKeyRateLimit(settleCtx, key.APIKeyID)
		}
	}
	return ErrPrepaidRequestExists
}

func (s *OpenAIGatewayService) ForwardPrepaidChat(ctx context.Context, c *gin.Context, account *Account, body []byte, key PrepaidUsageKey, maxTokens int, input OpenAIRecordUsageInput, previous *PrepaidChatFailover) (*OpenAIForwardResult, error) {
	if s.cfg == nil || !s.cfg.Billing.DurablePrepaid || input.APIKey == nil || input.User == nil ||
		input.APIKey.ID != key.APIKeyID || input.APIKey.UserID != input.User.ID || input.Subscription != nil {
		return nil, ErrPrepaidUsageUnavailable
	}
	if !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityPrepaidChat) {
		return nil, ErrPrepaidUsageUnavailable.WithCause(errors.New("prepaid chat requires a native Chat Completions API-key account"))
	}
	request := &prepaidChat{key: key, usage: input, maxTokens: maxTokens, gatewayTraceID: uuid.NewString()}
	if s.cfg.Billing.PrivateModelIdentityEnabled() {
		if !s.cfg.Billing.AllowsPrivateModelAlias(input.OriginalModel) {
			return nil, ErrPrepaidUsageUnavailable
		}
		request.publicModelAlias = input.OriginalModel
	}
	if previous != nil {
		if request.publicModelAlias == "" || previous.key != key || previous.attempt.AccountID == account.ID {
			return nil, ErrPrepaidRequestConflict
		}
		request.gatewayTraceID = previous.traceID
		request.previous = previous
	}
	ctx = logger.IntoContext(ctx, logger.FromContext(ctx).With(zap.String("gateway_trace_id", request.gatewayTraceID)))
	ctx = context.WithValue(ctx, prepaidChatContextKey{}, request)
	if gjson.GetBytes(body, "stream").Bool() {
		if request.publicModelAlias == "" {
			return nil, ErrPrepaidUsageUnavailable
		}
		request.streamIncludeUsage = gjson.GetBytes(body, "stream_options.include_usage").Bool()
		streamCtx, cancel := context.WithCancelCause(ctx)
		defer cancel(nil)
		request.streamCtx = streamCtx
		if timeout := s.openAIFirstOutputTimeout(""); timeout > 0 {
			request.firstOutputTimer = time.AfterFunc(timeout, func() { cancel(context.DeadlineExceeded) })
			defer request.firstOutputTimer.Stop()
		}
	}
	original := c.Request
	c.Request = original.WithContext(ctx)
	defer func() { c.Request = original }()
	result, err := s.ForwardAsChatCompletions(ctx, c, account, body, "", "")
	var failover *UpstreamFailoverError
	if request.publicModelAlias != "" && request.attempt.AccountID != 0 && !c.Writer.Written() && ctx.Err() == nil &&
		errors.As(err, &failover) && failover.ShouldRetryNextAccount() {
		request.attempt.UpstreamRequestID = request.upstreamRequestID
		return nil, &PrepaidChatFailover{key: key, traceID: request.gatewayTraceID, attempt: request.attempt, cause: failover}
	}
	return result, err
}

func (s *OpenAIGatewayService) holdPrepaidChat(ctx context.Context, request *prepaidChat, account *Account, billingModel string, bodyBytes int) error {
	repo, ok := s.usageBillingRepo.(PrepaidUsageRepository)
	if !ok {
		return ErrPrepaidUsageUnavailable
	}
	priceModel := billingModel
	// A configured customer rate can exceed the price of the provider model.
	// Use the same explicit price source before holding funds and at settlement.
	var configuredModel string
	switch request.usage.BillingModelSource {
	case BillingModelSourceRequested:
		configuredModel = request.usage.OriginalModel
	case BillingModelSourceChannelMapped:
		configuredModel = request.usage.ChannelMappedModel
	}
	if configuredModel != "" && configuredModel != billingModel &&
		hasExplicitChannelOrGroupRate(s.resolveOpenAIChannelPricing(ctx, configuredModel, request.usage.APIKey)) {
		priceModel = configuredModel
	}
	estimate, priced := s.EstimateInflightReservation(ctx, request.usage.APIKey, InflightEstimateRequest{
		Model: priceModel, BodyBytes: bodyBytes, MaxTokens: request.maxTokens, Kind: InflightEstimateToken,
	})
	if !priced || QuantizeUsageBillingAmount(estimate) <= 0 {
		return ErrPrepaidUsageUnavailable.WithCause(errors.New("prepaid chat requires a positive price estimate"))
	}
	if limit := s.cfg.Billing.InflightReservation.MaxReservationUSD; limit > 0 && estimate > limit {
		return ErrPrepaidUsageUnavailable.WithCause(errors.New("prepaid price estimate exceeds configured reservation limit"))
	}
	hold := PrepaidUsageReservation{
		Key: request.key, UserID: request.usage.User.ID, AccountID: account.ID, Model: billingModel, Amount: estimate,
		GatewayTraceID: request.gatewayTraceID,
	}
	var err error
	var number int
	if request.previous == nil {
		err = repo.ReservePrepaidUsage(ctx, hold)
	} else {
		err = repo.MovePrepaidUsageHold(ctx, hold, request.previous.attempt)
		number = request.previous.attempt.Number + 1
	}
	if err != nil {
		return err
	}
	request.attempt = PrepaidUsageAttempt{AccountID: account.ID, Number: number}
	cacheCtx, cancel := detachedBillingContext(ctx)
	defer cancel()
	s.invalidatePrepaidBalance(cacheCtx, request.usage.User.ID)
	return nil
}

func (s *OpenAIGatewayService) settlePrepaidChat(ctx context.Context, request *prepaidChat, account *Account, result *OpenAIForwardResult) error {
	input := request.usage
	input.Result, input.Account = result, account
	input.UpstreamEndpoint = grokChatRawEndpoint
	billingCtx, cancel := detachedBillingContext(ctx)
	defer cancel()
	if err := s.RecordUsage(billingCtx, &input); err != nil {
		return ErrPrepaidUsageUnavailable.WithCause(err)
	}
	if !request.committed {
		return ErrPrepaidUsageUnavailable
	}
	return nil
}

func (s *OpenAIGatewayService) invalidatePrepaidBalance(ctx context.Context, userID int64) {
	if s.billingCacheService != nil {
		_ = s.billingCacheService.InvalidateUserBalance(ctx, userID)
	}
}
