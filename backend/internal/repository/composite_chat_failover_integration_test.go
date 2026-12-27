//go:build integration

package repository

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

const (
	failoverKimi      = "kimi-k3"
	failoverAnthropic = "claude-sonnet-4-5"
	chatRoleFrame     = `data: {"id":"kimi-role","model":"kimi-k3","choices":[{"index":0,"delta":{"role":"assistant"}}]}` + "\n\n"
	chatContentFrame  = `data: {"id":"kimi-content","model":"kimi-k3","choices":[{"index":0,"delta":{"content":"kimi answer"}}],"usage":{"prompt_tokens":8,"completion_tokens":3}}` + "\n\n"
	chatUsageFrame    = `data: {"choices":[],"usage":{"prompt_tokens":8,"completion_tokens":3}}` + "\n\ndata: [DONE]\n\n"
	messageStart      = "event: message_start\n" + `data: {"type":"message_start","message":{"id":"msg_fixture","type":"message","role":"assistant","model":"claude-sonnet-4-5","content":[],"usage":{"input_tokens":12,"output_tokens":1}}}` + "\n\n"
	messageContent    = "event: content_block_delta\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"anthropic answer"}}` + "\n\n"
	messagePartial    = "event: message_delta\n" + `data: {"type":"message_delta","delta":{},"usage":{"output_tokens":5}}` + "\n\n"
	messageStop       = "event: message_delta\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}` + "\n\nevent: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	messageOverload   = "event: error\n" + `data: {"type":"error","error":{"type":"overloaded_error","message":"capacity exhausted"}}` + "\n\n"
	messageRateLimit  = "event: error\n" + `data: {"type":"error","error":{"type":"rate_limit_error","message":"rate limited"}}` + "\n\n"
)

type compositeFailoverAttempt struct {
	platform, path, model, content string
	stream                         bool
}

func TestCompositeChatFailoverBilling(t *testing.T) {
	for _, tc := range []struct {
		name, first, mode string
		fallback          bool
	}{
		{"kimi-http-429-before-output", service.PlatformKimi, "429", true},
		{"anthropic-header-timeout", service.PlatformAnthropic, "header-timeout", true},
		{"kimi-idle-after-role", service.PlatformKimi, "preamble-timeout", true},
		{"anthropic-overload-after-preamble", service.PlatformAnthropic, "preamble-error", true},
		{"kimi-timeout-after-content", service.PlatformKimi, "partial-timeout", false},
		{"anthropic-rate-limit-after-content", service.PlatformAnthropic, "partial-error", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			client := testEntClient(t)
			suffix := uuid.NewString()
			user := mustCreateUser(t, client, &service.User{Email: suffix + "@example.test", Balance: 10})
			group := mustCreateGroup(t, client, &service.Group{Name: "failover-" + suffix, Platform: service.PlatformComposite,
				SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1})
			key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, GroupID: &group.ID, Key: "sk-failover-" + suffix})

			attempts := make(chan compositeFailoverAttempt, 10)
			accounts := make(map[string]*service.Account)
			platforms := []string{service.PlatformKimi, service.PlatformAnthropic}
			for _, platform := range platforms {
				model := failoverAnthropic
				credentials := map[string]any{"api_key": "provider-test"}
				if platform == service.PlatformKimi {
					model = failoverKimi
					credentials["api_protocol"] = service.APIProtocolChatCompletions
				}
				credentials["model_mapping"] = map[string]any{"public-chat": model}
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					if err != nil {
						http.Error(w, "fixture input error", http.StatusBadRequest)
						return
					}
					select {
					case attempts <- compositeFailoverAttempt{platform, r.URL.Path, gjson.GetBytes(body, "model").String(),
						failoverFixtureText(body), gjson.GetBytes(body, "stream").Bool()}:
					case <-r.Context().Done():
						return
					}
					writeFailoverStreamFixture(w, r, platform, tc.first, tc.mode)
				}))
				t.Cleanup(server.Close)
				credentials["base_url"] = server.URL
				priority := 10
				if platform == tc.first {
					priority = 1
				}
				account := mustCreateAccount(t, client, &service.Account{Name: "failover-" + platform + "-" + suffix,
					Platform: platform, Type: service.AccountTypeAPIKey, Credentials: credentials, Priority: priority})
				mustBindAccountToGroup(t, client, account.ID, group.ID, priority)
				accounts[platform] = account
			}

			cfg := &config.Config{RunMode: config.RunModeStandard}
			cfg.Default.RateMultiplier = 1
			cfg.Gateway.ResponseHeaderTimeout = 1
			cfg.Gateway.OpenAIResponseHeaderTimeout = 1
			cfg.Gateway.StreamDataIntervalTimeout = 1
			cfg.Gateway.MaxAccountSwitches = 1
			cfg.Security.URLAllowlist.AllowInsecureHTTP = true
			cfg.Security.URLAllowlist.AllowPrivateHosts = true
			users := NewUserRepository(client, integrationDB)
			groups := NewGroupRepository(client, integrationDB)
			keyRepo := NewAPIKeyRepository(client, integrationDB)
			keys := service.NewAPIKeyService(keyRepo, users, groups, nil, nil, nil, cfg)
			accountRepo := NewAccountRepository(client, integrationDB, nil)
			usageLogs := NewUsageLogRepository(client, integrationDB)
			billingRepo := NewUsageBillingRepository(client, integrationDB)
			billing := service.NewBillingService(cfg, nil)
			limits := service.NewRateLimitService(accountRepo, usageLogs, cfg, nil, nil)
			cache := service.NewBillingCacheService(NewBillingCache(integrationRedis), users, nil, keyRepo, nil, nil, cfg, nil)
			t.Cleanup(cache.Stop)
			concurrency := service.NewConcurrencyService(NewConcurrencyCache(integrationRedis, 5, 10))
			transport := NewHTTPUpstream(cfg)
			deferred := &service.DeferredService{}
			gateway := service.NewGatewayService(accountRepo, groups, usageLogs, billingRepo, users, nil, nil, nil,
				cfg, nil, concurrency, billing, limits, cache, nil, transport, deferred, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			openai := service.NewOpenAIGatewayService(accountRepo, usageLogs, billingRepo, users, nil, nil, nil, cfg,
				nil, concurrency, billing, limits, cache, transport, deferred, nil, nil, nil, nil, nil, nil, nil)
			entry := handler.NewGatewayHandler(gateway, openai, nil, nil, nil, concurrency, cache, nil, keys,
				nil, nil, nil, nil, cfg, nil)
			router := gin.New()
			router.POST("/v1/chat/completions", middleware.RequestLogger(), middleware.ClientRequestID(),
				gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg)),
				func(c *gin.Context) {
					c.Request = c.Request.WithContext(service.WithCompositeCandidatePlatforms(c.Request.Context(), platforms))
				}, entry.ChatCompletions)
			body := `{"model":"public-chat","stream":true,"max_tokens":32,"messages":[{"role":"user","content":"fixture question"}]}`
			req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body)).WithContext(ctx)
			req.Header.Set("Authorization", "Bearer "+key.Key)
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code, w.Body.String())

			winner := tc.first
			wantAttempts := 1
			if tc.fallback {
				wantAttempts++
				if tc.first == service.PlatformAnthropic {
					winner = service.PlatformKimi
				} else {
					winner = service.PlatformAnthropic
				}
				require.Equal(t, 1, strings.Count(w.Body.String(), "data: [DONE]"), w.Body.String())
				require.NotContains(t, w.Body.String(), `"error":`)
				if tc.first == service.PlatformKimi {
					require.NotContains(t, w.Body.String(), `"id":"kimi-role"`)
				} else {
					require.NotContains(t, w.Body.String(), "msg_fixture")
				}
			} else {
				require.NotContains(t, w.Body.String(), "data: [DONE]")
				require.Equal(t, 1, strings.Count(w.Body.String(), `"error":`), w.Body.String())
			}
			require.Len(t, attempts, wantAttempts, w.Body.String())
			for _, platform := range []string{tc.first, winner}[:wantAttempts] {
				seen := <-attempts
				require.Equal(t, platform, seen.platform)
				if platform == service.PlatformAnthropic {
					require.Equal(t, "/v1/messages", seen.path)
					require.Equal(t, failoverAnthropic, seen.model)
				} else {
					require.Equal(t, "/v1/chat/completions", seen.path)
					require.Equal(t, failoverKimi, seen.model)
				}
				require.Equal(t, "fixture question", seen.content)
				require.True(t, seen.stream)
			}
			input, output := 8, 3
			if winner == service.PlatformAnthropic {
				input, output = 12, 5
			}
			require.Contains(t, w.Body.String(), winner+" answer")
			require.Contains(t, w.Body.String(), `"model":"public-chat"`)
			assertCompositeFailoverChargedOnce(t, ctx, user.ID, accounts[winner].ID, input, output)
		})
	}
}

func failoverFixtureText(body []byte) string {
	content := gjson.GetBytes(body, "messages.0.content")
	if content.IsArray() {
		return content.Get("0.text").String()
	}
	return content.String()
}

func writeFailoverStreamFixture(w http.ResponseWriter, r *http.Request, platform, first, mode string) {
	if platform != first {
		mode = "success"
	}
	if mode == "429" {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"type":"rate_limit_error","message":"rate limited"}}`)
		return
	}
	if mode == "header-timeout" {
		<-r.Context().Done()
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Request-ID", "fixture-"+platform)
	var frames string
	switch mode {
	case "preamble-timeout":
		frames = ": heartbeat\n\n" + chatRoleFrame
	case "preamble-error":
		frames = messageStart + messageOverload
	case "partial-timeout":
		frames = chatRoleFrame + chatContentFrame + chatContentFrame
	case "partial-error":
		frames = messageStart + messageContent + messagePartial + messageRateLimit
	default:
		if platform == service.PlatformAnthropic {
			frames = messageStart + messageContent + messageStop
		} else {
			frames = chatRoleFrame + chatContentFrame + chatUsageFrame
		}
	}
	_, _ = fmt.Fprint(w, frames)
	w.(http.Flusher).Flush()
	if strings.HasSuffix(mode, "timeout") {
		<-r.Context().Done()
	}
}

func assertCompositeFailoverChargedOnce(t *testing.T, ctx context.Context, userID, accountID int64, input, output int) {
	t.Helper()
	var receipts, logs int
	var correctAccount, correctUsage, walletMatches bool
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(BOOL_AND(account_id = $2), FALSE),
			COALESCE(SUM(balance_cost) > 0 AND SUM(balance_cost) = 10 - (SELECT balance FROM users WHERE id = $1), FALSE)
		FROM usage_billing_settlements WHERE user_id = $1
	`, userID, accountID).Scan(&receipts, &correctAccount, &walletMatches))
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(BOOL_AND(account_id = $2 AND input_tokens = $3 AND output_tokens = $4), FALSE)
		FROM usage_logs WHERE user_id = $1
	`, userID, accountID, input, output).Scan(&logs, &correctUsage))
	require.Equal(t, 1, receipts)
	require.Equal(t, 1, logs)
	require.True(t, correctAccount, "receipt belongs to the serving provider")
	require.True(t, correctUsage, "usage log contains only the serving provider's cumulative tokens")
	require.True(t, walletMatches, "wallet debit equals the receipt amount")
}
