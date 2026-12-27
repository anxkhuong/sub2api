//go:build unit

package service

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type prepaidChatRepoStub struct {
	UsageBillingRepository
	state   string
	reserve func(PrepaidUsageReservation) error
	stage   func(*UsageBillingCommand) error
	settle  func() (*UsageBillingApplyResult, error)
}

func (r prepaidChatRepoStub) GetPrepaidUsageState(context.Context, PrepaidUsageKey) (string, error) {
	return r.state, nil
}

func (r prepaidChatRepoStub) ReservePrepaidUsage(_ context.Context, hold PrepaidUsageReservation) error {
	return r.reserve(hold)
}

func (r prepaidChatRepoStub) StagePrepaidUsage(_ context.Context, _ PrepaidUsageKey, cmd *UsageBillingCommand) error {
	return r.stage(cmd)
}

func (r prepaidChatRepoStub) MovePrepaidUsageHold(context.Context, PrepaidUsageReservation, PrepaidUsageAttempt) error {
	return errors.New("unexpected prepaid failover in single-attempt test")
}

func (r prepaidChatRepoStub) SettlePrepaidUsage(context.Context, PrepaidUsageKey) (*UsageBillingApplyResult, error) {
	return r.settle()
}

func TestPrepaidChatHoldAndSettlementGateIO(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		reserveErr, settleErr error
		missingUsage          bool
	}{
		{name: "insufficient funds never call upstream", reserveErr: ErrInsufficientBalance},
		{name: "missing usage never sends success", missingUsage: true},
		{name: "settlement failure never sends success", settleErr: errors.New("commit failed")},
		{name: "settled before success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := []byte(`{"model":"gpt-5.4","messages":[{"role":"user","content":"hello"}]}`)
			writer := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(writer)
			user := &User{ID: 12, Balance: 10}
			apiKey := &APIKey{ID: 21, UserID: user.ID, User: user}
			key := PrepaidUsageKey{APIKeyID: apiKey.ID, RequestID: "prepaid:test", PayloadHash: HashUsageRequestPayload(body)}
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil)
			response := `{"id":"upstream-test","model":"gpt-5.4","choices":[{"index":0}]} `
			if !tc.missingUsage {
				response = `{"id":"upstream-test","model":"gpt-5.4","choices":[{"index":0}],"usage":{"prompt_tokens":4,"completion_tokens":5}}`
			}
			upstream := &httpUpstreamRecorder{resp: &http.Response{
				StatusCode: 200, Header: http.Header{"X-Request-Id": {"upstream-test"}}, Body: io.NopCloser(strings.NewReader(response)),
			}}
			staged := false
			cfg := rawChatCompletionsTestConfig()
			cfg.Billing.DurablePrepaid = true
			cfg.Default.RateMultiplier = 1
			svc := &OpenAIGatewayService{cfg: cfg, billingService: NewBillingService(cfg, nil), httpUpstream: upstream, deferredService: &DeferredService{}}
			svc.usageBillingRepo = prepaidChatRepoStub{
				reserve: func(hold PrepaidUsageReservation) error {
					require.Nil(t, upstream.lastReq)
					require.Equal(t, key, hold.Key)
					require.Positive(t, hold.Amount)
					return tc.reserveErr
				},
				stage: func(cmd *UsageBillingCommand) error {
					require.NotNil(t, upstream.lastReq)
					require.False(t, c.Writer.Written())
					require.Equal(t, key.RequestID, cmd.RequestID)
					require.Equal(t, "upstream-test", cmd.PrepaidUpstreamRequestID)
					require.Positive(t, cmd.BalanceCost)
					staged = true
					return nil
				},
				settle: func() (*UsageBillingApplyResult, error) {
					require.True(t, staged)
					require.False(t, c.Writer.Written())
					charged := 0.00001
					return &UsageBillingApplyResult{Applied: true, PrepaidBalanceCost: &charged}, tc.settleErr
				},
			}
			account := rawChatCompletionsTestAccount()
			account.Extra = map[string]any{openai_compat.ExtraKeyResponsesMode: string(openai_compat.ResponsesSupportModeForceChatCompletions)}
			input := OpenAIRecordUsageInput{APIKey: apiKey, User: user}
			_, err := svc.ForwardPrepaidChat(c.Request.Context(), c, account, body, key, 32, input, nil)
			if tc.reserveErr != nil {
				require.ErrorIs(t, err, tc.reserveErr)
				require.Nil(t, upstream.lastReq)
			} else {
				require.NotNil(t, upstream.lastReq)
				require.Nil(t, upstream.lastReq.GetBody)
				require.True(t, HTTPUpstreamRedirectsDisabled(upstream.lastReq.Context()))
			}
			if tc.missingUsage || tc.reserveErr != nil {
				require.False(t, staged)
			}
			if tc.reserveErr != nil || tc.settleErr != nil || tc.missingUsage {
				require.Error(t, err)
				require.False(t, c.Writer.Written())
				return
			}
			require.NoError(t, err)
			require.Equal(t, http.StatusOK, writer.Code)
			require.Contains(t, writer.Body.String(), "upstream-test")
		})
	}
}

func TestPrepaidChatRetryOnlySettlesReadyUsage(t *testing.T) {
	for _, state := range []string{"", "held", PrepaidUsageReady, "settled", "released"} {
		t.Run("state="+state, func(t *testing.T) {
			settlements := 0
			svc := &OpenAIGatewayService{usageBillingRepo: prepaidChatRepoStub{
				state: state,
				settle: func() (*UsageBillingApplyResult, error) {
					settlements++
					return &UsageBillingApplyResult{Applied: true}, nil
				},
			}}
			err := svc.CheckPrepaidChatRetry(context.Background(), PrepaidUsageKey{APIKeyID: 21, RequestID: "prepaid:test"}, 12)
			if state == "" {
				require.NoError(t, err)
			} else {
				require.ErrorIs(t, err, ErrPrepaidRequestExists)
			}
			if state == PrepaidUsageReady {
				require.Equal(t, 1, settlements)
			} else {
				require.Zero(t, settlements)
			}
		})
	}
}
