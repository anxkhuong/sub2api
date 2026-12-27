//go:build integration

package repository

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestPrivateChatSSEFailover(t *testing.T) {
	testPrivateChatSSEFailover(t, false)
}

func TestNanoGPTPrivateChat(t *testing.T) {
	testPrivateChatSSEFailover(t, true)
}

func TestNanoGPTProviderCatalog(t *testing.T) {
	account := &service.Account{Platform: service.PlatformNanoGPT, Type: service.AccountTypeAPIKey}
	require.Equal(t, "https://api.nano-gpt.com/api/v1", account.GetOpenAIBaseURL())
	require.True(t, account.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityPrepaidChat))
	account.Type = service.AccountTypeOAuth
	require.False(t, account.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityPrepaidChat))
	account.Platform, account.Type = service.PlatformOpenAI, service.AccountTypeAPIKey
	require.False(t, account.SupportsOpenAIEndpointCapability(service.OpenAIEndpointCapabilityPrepaidChat))
	raw, err := os.ReadFile("../../../frontend/src/constants/platformCatalog.builtin.json")
	require.NoError(t, err)
	catalog, err := json.Marshal(service.BuildPlatformCatalog())
	require.NoError(t, err)
	require.JSONEq(t, string(catalog), string(raw))
}

func testPrivateChatSSEFailover(t *testing.T, nano bool) {
	t.Helper()
	type scenario struct {
		mode         string
		fallback     bool
		settled      bool
		includeUsage bool
	}
	cases := []scenario{
		{"http-429", true, true, true},
		{"first-output-timeout", true, true, true},
		{"error-after-preamble", true, true, false},
		{"error-after-content", false, false, true},
		{"error-after-usage", false, true, true},
	}
	if nano {
		cases = append(cases, scenario{"native-group", false, true, true}, scenario{"pinned-route", false, true, true})
	}
	for _, tc := range cases {
		t.Run(tc.mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			client := testEntClient(t)
			requestID := uuid.NewString()
			billingID := "prepaid:" + requestID
			user := mustCreateUser(t, client, &service.User{Email: requestID + "@example.test", Balance: 10})
			groupPlatform := service.PlatformOpenAI
			if nano {
				groupPlatform = service.PlatformComposite
				if tc.mode == "native-group" {
					groupPlatform = service.PlatformNanoGPT
				}
			}
			group := mustCreateGroup(t, client, &service.Group{Name: "private-sse-" + requestID, Platform: groupPlatform,
				SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1})
			key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, GroupID: &group.ID, Key: "sk-private-sse-" + requestID})
			const alias = "chat-pro"
			models := []string{"gpt-5.4-mini", "gpt-5.4"}
			if nano {
				models[0] = "openai/" + models[0]
			}
			accounts := make([]*service.Account, len(models))
			continuePrimary := make(chan struct{})
			type attempt struct {
				accountID                           int64
				priorAttempts                       int
				trace, savedTrace, state            string
				body, forcedModel, language, cursor string
				userAgent                           string
				path, auth, provider, billingMode   string
				err                                 error
			}
			observed := make(chan attempt, 4)
			for i, model := range models {
				platform, basePath := service.PlatformOpenAI, ""
				if nano && i == 0 {
					platform, basePath = service.PlatformNanoGPT, "/api/v1"
				}
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, _ := io.ReadAll(r.Body)
					a := attempt{body: string(body), forcedModel: r.Header.Get("X-Model"), language: r.Header.Get("Accept-Language"),
						userAgent: r.UserAgent(), trace: r.Header.Get("X-Client-Request-ID"), cursor: r.Header.Get("Last-Event-ID"),
						path: r.URL.Path, auth: r.Header.Get("Authorization"), provider: r.Header.Get("X-Provider"), billingMode: r.Header.Get("X-Billing-Mode")}
					a.err = integrationDB.QueryRowContext(r.Context(), `
						SELECT account_id, jsonb_array_length(superseded_attempts), gateway_trace_id::text, state
						FROM prepaid_usage_requests WHERE api_key_id = $1 AND request_id = $2
					`, key.ID, billingID).Scan(&a.accountID, &a.priorAttempts, &a.savedTrace, &a.state)
					observed <- a
					mode := tc.mode
					if i > 0 {
						mode = "success"
					}
					writePrivateSSEFixture(w, r, mode, model, continuePrimary)
				}))
				t.Cleanup(upstream.Close)
				accounts[i] = mustCreateAccount(t, client, &service.Account{
					Name: "private-sse-" + model + requestID, Platform: platform, Type: service.AccountTypeAPIKey, Priority: 1 + i*9,
					Credentials: map[string]any{"base_url": upstream.URL + basePath, "api_key": "upstream-fixture-" + platform, "model_mapping": map[string]any{alias: model, model: model}},
					Extra:       map[string]any{openai_compat.ExtraKeyResponsesMode: "force_chat_completions"},
				})
				mustBindAccountToGroup(t, client, accounts[i].ID, group.ID, 1+i*9)
			}

			cfg := &config.Config{RunMode: config.RunModeStandard, Billing: config.BillingConfig{DurablePrepaid: true, PrivateModelAliases: []string{alias}}}
			cfg.Default.RateMultiplier = 1
			cfg.Gateway.MaxBodySize = 1 << 20
			cfg.Gateway.MaxAccountSwitches = 1
			cfg.Gateway.OpenAIFirstOutputTimeoutSeconds = 2
			cfg.Gateway.StreamDataIntervalTimeout = 4
			cfg.Security.URLAllowlist.AllowInsecureHTTP, cfg.Security.URLAllowlist.AllowPrivateHosts = true, true
			cfg.Security.ResponseHeaders.Enabled = true
			cfg.Security.ResponseHeaders.AdditionalAllowed = []string{"X-Provider-Model", "X-Request-ID", "Retry-After", "Last-Event-ID"}
			users := NewUserRepository(client, integrationDB)
			groups := NewGroupRepository(client, integrationDB)
			keyRepo := NewAPIKeyRepository(client, integrationDB)
			keys := service.NewAPIKeyService(keyRepo, users, groups, nil, nil, nil, cfg)
			cache := service.NewBillingCacheService(NewBillingCache(integrationRedis), users, nil, keyRepo, nil, nil, cfg, nil)
			t.Cleanup(cache.Stop)
			concurrency := service.NewConcurrencyService(NewConcurrencyCache(integrationRedis, 5, 10))
			accountRepo := NewAccountRepository(client, integrationDB, nil)
			billing := service.NewBillingService(cfg, nil)
			transport, deferred := NewHTTPUpstream(cfg), &service.DeferredService{}
			var channelService *service.ChannelService
			var pricingResolver *service.ModelPricingResolver
			inputRate, outputRate := 0.003, 0.004
			if tc.mode == "native-group" {
				channelRepo := NewChannelRepository(integrationDB)
				require.NoError(t, channelRepo.Create(ctx, &service.Channel{
					Name: "nano-test-" + requestID, Status: service.StatusActive, GroupIDs: []int64{group.ID},
					BillingModelSource: service.BillingModelSourceRequested,
					ModelPricing: []service.ChannelModelPricing{{Platform: service.PlatformNanoGPT, Models: []string{alias},
						BillingMode: service.BillingModeToken, InputPrice: &inputRate, OutputPrice: &outputRate}},
				}))
				channelService = service.NewChannelService(channelRepo, groups, nil, nil, nil)
				pricingResolver = service.NewModelPricingResolver(channelService, billing)
			}
			openai := service.NewOpenAIGatewayService(accountRepo, NewUsageLogRepository(client, integrationDB),
				NewUsageBillingRepository(client, integrationDB), users, nil, nil, nil, cfg, nil, concurrency,
				billing, nil, cache, transport, deferred, nil, nil, pricingResolver, channelService, nil, nil, nil)
			entry := handler.NewOpenAIGatewayHandler(openai, concurrency, cache, keys, nil, nil, nil, nil, cfg)
			router := gin.New()
			router.Use(middleware.RequestLogger())
			routeRepo := NewCompositeModelRouteRepository(client)
			if tc.mode == "pinned-route" {
				require.NoError(t, routeRepo.Create(ctx, &service.CompositeModelRoute{
					GroupID: group.ID, PublicModel: alias, TargetPlatform: service.PlatformNanoGPT, UpstreamModel: models[0],
					MatchType: service.CompositeRouteMatchExact, Endpoint: service.CompositeRouteEndpointAny, Enabled: true,
				}))
			}
			resolver := service.NewCompositeRouteResolver(routeRepo)
			service.NewGatewayService(accountRepo, groups, nil, nil, users, nil, nil, nil, cfg, nil,
				concurrency, billing, nil, cache, nil, transport, deferred, nil, nil, nil, nil, nil, nil, nil, nil, resolver, nil, nil)
			routes.RegisterGatewayRoutes(router, &handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: entry,
				AsyncImage: handler.NewAsyncImageHandler(nil, nil)}, middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg), keys, nil, nil, nil, resolver, cfg)
			gateway := httptest.NewServer(router)
			t.Cleanup(gateway.Close)
			request := func() *http.Response {
				body := fmt.Sprintf(`{"model":"chat-pro","stream":true,"stream_options":{"include_usage":%t},"max_tokens":32,"messages":[{"role":"user","content":"hello"}]}`, tc.includeUsage)
				req, err := http.NewRequestWithContext(ctx, http.MethodPost, gateway.URL+"/v1/chat/completions", strings.NewReader(body))
				require.NoError(t, err)
				req.Header.Set("Authorization", "Bearer "+key.Key)
				req.Header.Set("Idempotency-Key", requestID)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Model", "force-vendor-model")
				req.Header.Set("Accept-Language", "force-language")
				req.Header.Set("User-Agent", "force-user-agent")
				req.Header.Set("Last-Event-ID", "force-provider-cursor")
				req.Header.Set("X-Client-Request-ID", "force-provider-trace")
				req.Header.Set("X-Provider", "force-backend")
				req.Header.Set("X-Billing-Mode", "paygo")
				resp, err := gateway.Client().Do(req)
				require.NoError(t, err)
				return resp
			}
			resp := request()
			defer resp.Body.Close()
			reader := bufio.NewReader(resp.Body)
			firstLine, err := reader.ReadString('\n')
			succeeded := tc.fallback || tc.mode == "native-group" || tc.mode == "pinned-route"
			if !succeeded && err == nil {
				concurrent := request()
				_ = concurrent.Body.Close()
				require.Equal(t, http.StatusConflict, concurrent.StatusCode)
			}
			close(continuePrimary)
			require.NoError(t, err)
			rest, err := io.ReadAll(reader)
			require.NoError(t, err)
			body := firstLine + string(rest)
			require.Equal(t, http.StatusOK, resp.StatusCode, body)
			require.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
			require.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
			for _, name := range []string{"X-Provider-Model", "Last-Event-ID", "Retry-After"} {
				require.Empty(t, resp.Header.Get(name))
			}
			require.NotContains(t, resp.Header.Get("X-Request-ID"), "vendor")
			trace := resp.Header.Get(service.GatewayTraceHeader)
			require.NoError(t, uuid.Validate(trace))
			require.Equal(t, billingID, resp.Header.Get(service.BillingRequestHeader))
			require.Contains(t, firstLine, `"model":"chat-pro"`)
			require.Contains(t, firstLine, "answer from ")
			require.Contains(t, body, `"content":"chat-pro."`)
			for _, secret := range []string{"gpt-5.4", "GPT-5.4", "vendor-", "system_fingerprint", "reasoning_content", "id: ", "event:"} {
				require.NotContains(t, body, secret)
			}
			wantAttempts, winner := 1, 0
			if tc.fallback {
				wantAttempts, winner = 2, 1
			}
			if succeeded {
				require.Equal(t, 1, strings.Count(body, "data: [DONE]"))
				require.NotContains(t, body, `"error":`)
				if tc.includeUsage {
					require.Equal(t, 1, strings.Count(body, `"prompt_tokens":11`))
				} else {
					require.NotContains(t, body, `"usage":`)
				}
			} else {
				require.NotContains(t, body, "[DONE]")
				require.NotContains(t, body, `"usage":`)
				require.Equal(t, 1, strings.Count(body, `"error":{"type":"service_error"`))
			}
			require.Len(t, observed, wantAttempts)
			for i := 0; i < wantAttempts; i++ {
				a := <-observed
				require.NoError(t, a.err)
				require.Equal(t, accounts[i].ID, a.accountID)
				require.Equal(t, "held", a.state)
				require.Equal(t, i, a.priorAttempts)
				require.Equal(t, trace, a.savedTrace)
				require.Equal(t, trace, a.trace)
				require.Empty(t, a.forcedModel)
				require.Empty(t, a.language)
				require.Empty(t, a.cursor)
				require.Empty(t, a.provider)
				require.Empty(t, a.billingMode)
				wantPath := "/v1/chat/completions"
				if accounts[i].Platform == service.PlatformNanoGPT {
					wantPath = "/api/v1/chat/completions"
				}
				require.Equal(t, wantPath, a.path)
				require.Equal(t, "Bearer upstream-fixture-"+accounts[i].Platform, a.auth)
				require.NotEqual(t, "force-user-agent", a.userAgent)
				require.Equal(t, models[i], gjson.Get(a.body, "model").String())
				require.True(t, gjson.Get(a.body, "stream_options.include_usage").Bool())
			}

			duplicate := request()
			defer duplicate.Body.Close()
			require.Equal(t, http.StatusConflict, duplicate.StatusCode)
			require.Empty(t, observed)
			if tc.settled {
				assertCompositeFailoverChargedOnce(t, ctx, user.ID, accounts[winner].ID, 11, 7)
				var receiptTrace, upstreamID string
				var charged float64
				require.NoError(t, integrationDB.QueryRowContext(ctx, `
					SELECT gateway_trace_id::text, upstream_request_id, balance_cost FROM usage_billing_settlements WHERE user_id = $1
				`, user.ID).Scan(&receiptTrace, &upstreamID, &charged))
				require.Equal(t, trace, receiptTrace)
				require.Equal(t, "vendor-request-"+models[winner], upstreamID)
				if tc.mode == "native-group" {
					require.InDelta(t, 11*inputRate+7*outputRate, charged, 1e-8)
				}
			} else {
				var receipts int
				var state string
				var frozen float64
				require.NoError(t, integrationDB.QueryRowContext(ctx, `
					SELECT p.state, u.frozen_balance, (SELECT count(*) FROM usage_billing_settlements WHERE user_id = u.id)
					FROM prepaid_usage_requests p JOIN users u ON u.id = p.user_id WHERE p.request_id = $1
				`, billingID).Scan(&state, &frozen, &receipts))
				require.Equal(t, "held", state)
				require.Positive(t, frozen)
				require.Zero(t, receipts)
			}
		})
	}
}

func writePrivateSSEFixture(w http.ResponseWriter, r *http.Request, mode, model string, continuePrimary <-chan struct{}) {
	w.Header().Set("X-Provider-Model", model)
	w.Header().Set("X-Request-ID", "vendor-request-"+model)
	w.Header().Set("Retry-After", "1")
	w.Header().Set("Last-Event-ID", "vendor-event-id")
	if mode == "http-429" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = fmt.Fprintf(w, `{"error":{"type":"rate_limit_error","message":"vendor-error %s"}}`, model)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	flusher := w.(http.Flusher)
	_, _ = fmt.Fprintf(w, "id: vendor-event-id\n: vendor-comment\ndata: {\"model\":%q,\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"reasoning\":\"vendor-preamble\"}}]}\n\n", model)
	const vendorError = "event: error\ndata: {\"error\":{\"code\":\"server_is_overloaded\",\"message\":\"vendor-overloaded\"}}\n\n"
	if mode == "first-output-timeout" {
		flusher.Flush()
		<-r.Context().Done()
		return
	}
	if mode == "error-after-preamble" {
		_, _ = io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":91,\"completion_tokens\":3}}\n\n"+vendorError)
		return
	}
	actualModel := model + "-2026-03-05"
	_, _ = fmt.Fprintf(w, "data: {\"id\":\"vendor-private-id\",\"model\":%q,\"system_fingerprint\":\"vendor-fingerprint\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"answer from GPT-\",\"reasoning_content\":\"vendor-reasoning\"}}]}\n\n", actualModel)
	flusher.Flush()
	if mode == "error-after-content" || mode == "error-after-usage" {
		// The gateway must flush the first projected chunk while upstream is still open.
		select {
		case <-continuePrimary:
		case <-r.Context().Done():
			return
		}
	}
	bareModel := actualModel[strings.LastIndexByte(actualModel, '/')+1:]
	_, _ = fmt.Fprintf(w, "data: {\"model\":%q,\"choices\":[{\"index\":0,\"delta\":{\"content\":%q}}]}\n\n", actualModel, strings.TrimPrefix(bareModel, "gpt-")+".")
	if mode == "error-after-content" {
		if strings.Contains(model, "/") {
			_, _ = io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":null,\"finish_reason\":\"error\"}]}\n\n")
			return
		}
		_, _ = io.WriteString(w, vendorError)
		return
	}
	const usage = "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":11,\"completion_tokens\":7,\"vendor_extension\":\"vendor-extra\"}}\n\n"
	_, _ = io.WriteString(w, "data: {\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}]}\n\n"+usage+usage)
	if mode == "error-after-usage" {
		_, _ = io.WriteString(w, vendorError)
		return
	}
	_, _ = io.WriteString(w, "data: [DONE]\n\n")
}
