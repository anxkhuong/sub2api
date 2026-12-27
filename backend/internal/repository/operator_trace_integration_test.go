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
	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai_compat"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestOperatorJWTAuthorization(t *testing.T) {
	ctx := context.Background()
	client := testEntClient(t)
	cfg := &config.Config{JWT: config.JWTConfig{Secret: "operator-rbac-fixture", ExpireHour: 1}}
	auth := service.NewAuthService(nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	users := service.NewUserService(NewUserRepository(client, integrationDB), nil, nil, nil)
	router := gin.New()
	admin := router.Group("/api/v1/admin", gin.HandlerFunc(middleware.NewAdminAuthMiddleware(auth, users, nil, nil)))
	handled := func(c *gin.Context) {
		role, _ := middleware.GetUserRoleFromContext(c)
		if domain.IsOperatorRole(role) {
			require.NotNil(t, adminaccess.RestrictedFromContext(c.Request.Context()))
			require.Nil(t, adminaccess.FromContext(c.Request.Context()))
		}
		c.Status(http.StatusNoContent)
	}
	admin.POST("/payment/orders/:id/refund", handled)
	admin.GET("/payment/orders/:id", handled)
	admin.GET("/usage", handled)
	admin.GET("/ops/concurrency", handled)
	admin.GET("/ops/request-errors/:id", handled)
	admin.POST("/users/:id/balance", handled)
	admin.PUT("/users/:id", handled)
	admin.GET("/backup/:id/download-url", handled)
	admin.GET("/future-route", handled)
	admin.POST("/compliance/accept", handled)

	tokens := make(map[string]string)
	actors := make(map[string]*service.User)
	for _, role := range []string{domain.RoleAdmin, domain.RoleUser, domain.RoleFinance, domain.RoleSupport, domain.RoleSRE} {
		user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.test", Role: role})
		token, err := auth.GenerateToken(ctx, user)
		require.NoError(t, err)
		tokens[role], actors[role] = token, user
	}
	request := func(token, method, path string) int {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/api/v1/admin"+path, nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		router.ServeHTTP(w, req)
		return w.Code
	}
	for _, tc := range []struct {
		role, method, path string
		status             int
	}{
		{"", "GET", "/payment/orders/1", 401},
		{domain.RoleUser, "GET", "/payment/orders/1", 403},
		{domain.RoleFinance, "POST", "/payment/orders/1/refund", 204},
		{domain.RoleFinance, "POST", "/users/1/balance", 403},
		{domain.RoleSupport, "GET", "/payment/orders/1", 204},
		{domain.RoleSupport, "GET", "/usage", 204},
		{domain.RoleSupport, "POST", "/compliance/accept", 204},
		{domain.RoleSupport, "POST", "/payment/orders/1/refund", 403},
		{domain.RoleSupport, "PUT", "/users/1", 403},
		{domain.RoleSRE, "GET", "/ops/concurrency", 204},
		{domain.RoleSRE, "GET", "/ops/request-errors/1", 403},
		{domain.RoleSRE, "GET", "/backup/1/download-url", 403},
		{domain.RoleSRE, "GET", "/future-route", 403},
		{domain.RoleAdmin, "GET", "/future-route", 204},
	} {
		t.Run(tc.role+" "+tc.method+" "+tc.path, func(t *testing.T) {
			require.Equal(t, tc.status, request(tokens[tc.role], tc.method, tc.path))
		})
	}
	require.NoError(t, client.User.UpdateOneID(actors[domain.RoleFinance].ID).SetRole(domain.RoleUser).Exec(ctx))
	require.Equal(t, http.StatusForbidden, request(tokens[domain.RoleFinance], "POST", "/payment/orders/1/refund"))
}

func TestPrepaidGatewayTraceToBillingReceipt(t *testing.T) {
	t.Run("prepaid", func(t *testing.T) { testPrepaidGatewayTraceToBillingReceipt(t, service.PlatformOpenAI, false) })
	t.Run("private_model", func(t *testing.T) { testPrepaidGatewayTraceToBillingReceipt(t, service.PlatformOpenAI, true) })
	t.Run("nanogpt_json", func(t *testing.T) { testPrepaidGatewayTraceToBillingReceipt(t, service.PlatformNanoGPT, true) })
}

func testPrepaidGatewayTraceToBillingReceipt(t *testing.T, platform string, private bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := testEntClient(t)
	suffix := uuid.NewString()
	user := mustCreateUser(t, client, &service.User{Email: suffix + "@example.test", Balance: 10})
	group := mustCreateGroup(t, client, &service.Group{Name: "trace-" + suffix, Platform: platform,
		SubscriptionType: service.SubscriptionTypeStandard, RateMultiplier: 1})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, GroupID: &group.ID, Key: "sk-trace-" + suffix})
	billingID := "prepaid:" + suffix
	sentModel, basePath := "gpt-5.4", ""
	if platform == service.PlatformNanoGPT {
		sentModel, basePath = "openai/gpt-5.4", "/api/v1"
	}
	publicModel := sentModel
	if private {
		publicModel = "chat-pro"
	}

	type upstreamObservation struct {
		path, sentTrace, savedTrace, state     string
		body, language, userAgent, modelHeader string
		err                                    error
	}
	observations := make(chan upstreamObservation, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, _ := io.ReadAll(req.Body)
		seen := upstreamObservation{path: req.URL.Path, sentTrace: req.Header.Get("X-Client-Request-ID"), body: string(body),
			language: req.Header.Get("Accept-Language"), userAgent: req.UserAgent(), modelHeader: req.Header.Get("X-Model")}
		if private && strings.Contains(seen.body, "fixture-error") {
			observations <- seen
			w.Header().Set("X-Provider-Model", sentModel)
			w.Header().Set("X-Request-ID", "error-provider-id")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = fmt.Fprint(w, `{"error":{"message":"provider endpoint rejected gpt-5.4","code":"provider_only_code"}}`)
			return
		}
		seen.err = integrationDB.QueryRowContext(req.Context(), `
			SELECT gateway_trace_id::text, state FROM prepaid_usage_requests WHERE api_key_id = $1 AND request_id = $2
		`, key.ID, billingID).Scan(&seen.savedTrace, &seen.state)
		observations <- seen
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-ID", "provider-trace-fixture")
		w.Header().Set(service.GatewayTraceHeader, "upstream-spoof")
		w.Header().Set("X-Provider-Model", sentModel)
		_, _ = fmt.Fprint(w, `{"id":"chatcmpl-fixture","model":"gpt-5.4-2026-03-05","system_fingerprint":"provider-fingerprint","choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"hello from GPT-5.4-2026-03-05","reasoning_content":"provider-reasoning"}}],"usage":{"prompt_tokens":4,"completion_tokens":5}}`)
	}))
	t.Cleanup(upstream.Close)
	credentials := map[string]any{"base_url": upstream.URL + basePath, "api_key": "upstream-fixture-key"}
	if private {
		credentials["model_mapping"] = map[string]any{publicModel: sentModel}
	}
	account := mustCreateAccount(t, client, &service.Account{
		Name: "trace-" + suffix, Platform: platform, Type: service.AccountTypeAPIKey,
		Credentials: credentials,
		Extra:       map[string]any{openai_compat.ExtraKeyResponsesMode: "force_chat_completions"},
	})
	mustBindAccountToGroup(t, client, account.ID, group.ID, 1)

	cfg := &config.Config{RunMode: config.RunModeStandard}
	cfg.Default.RateMultiplier = 1
	cfg.Billing.DurablePrepaid = true
	if private {
		cfg.Billing.PrivateModelAliases = []string{publicModel}
		cfg.Security.ResponseHeaders.Enabled = true
		cfg.Security.ResponseHeaders.AdditionalAllowed = []string{"X-Provider-Model", "X-Request-ID"}
	}
	cfg.Security.URLAllowlist.AllowInsecureHTTP = true
	cfg.Security.URLAllowlist.AllowPrivateHosts = true
	userRepo := NewUserRepository(client, integrationDB)
	keyRepo := NewAPIKeyRepository(client, integrationDB)
	keys := service.NewAPIKeyService(keyRepo, userRepo, NewGroupRepository(client, integrationDB), nil, nil, nil, cfg)
	billingCache := service.NewBillingCacheService(NewBillingCache(integrationRedis), userRepo, nil, keyRepo, nil, nil, cfg, nil)
	t.Cleanup(billingCache.Stop)
	concurrency := service.NewConcurrencyService(NewConcurrencyCache(integrationRedis, 5, 10))
	gatewaySvc := service.NewOpenAIGatewayService(
		NewAccountRepository(client, integrationDB, nil), nil, NewUsageBillingRepository(client, integrationDB), userRepo,
		nil, nil, nil, cfg, nil, concurrency, service.NewBillingService(cfg, nil), nil, billingCache,
		NewHTTPUpstream(cfg), &service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil,
	)
	gateway := handler.NewOpenAIGatewayHandler(gatewaySvc, concurrency, billingCache, keys, nil, nil, nil, nil, cfg)
	router := gin.New()
	router.Use(middleware.RequestLogger())
	if private {
		router.Use(middleware.PrivateChatGateway())
	}
	router.POST("/v1/chat/completions", middleware.ClientRequestID(), handler.OpsErrorLoggerMiddleware(nil),
		gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg)), gateway.ChatCompletions)
	request := func(body, requestID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Authorization", "Bearer "+key.Key)
		req.Header.Set("Idempotency-Key", requestID)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(service.GatewayTraceHeader, "client-spoof")
		req.Header.Set("X-Client-Request-ID", "client-spoof")
		req.Header.Set("Accept-Language", "client-language")
		req.Header.Set("User-Agent", "client-agent")
		req.Header.Set("X-Model", "client-model")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	body := fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"hello"}],"max_completion_tokens":32}`, publicModel)
	w := request(body, suffix)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	trace := w.Header().Get(service.GatewayTraceHeader)
	_, err := uuid.Parse(trace)
	require.NoError(t, err)
	require.Equal(t, billingID, w.Header().Get("X-Billing-Request-ID"))
	seen := <-observations
	require.NoError(t, seen.err)
	wantPath := "/v1/chat/completions"
	if platform == service.PlatformNanoGPT {
		wantPath = "/api/v1/chat/completions"
		require.Contains(t, seen.body, `"include_usage":true`)
	}
	require.Equal(t, wantPath, seen.path)
	require.Equal(t, trace, seen.sentTrace)
	require.Equal(t, trace, seen.savedTrace)
	require.Equal(t, "held", seen.state)
	if private {
		require.Contains(t, seen.body, fmt.Sprintf(`"model":%q`, sentModel))
		require.Empty(t, seen.language)
		require.NotEqual(t, "client-agent", seen.userAgent)
		require.Empty(t, seen.modelHeader)
		require.Equal(t, "application/json", w.Header().Get("Content-Type"))
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
		require.Empty(t, w.Header().Get("X-Provider-Model"))
		require.NotEqual(t, "provider-trace-fixture", w.Header().Get("X-Request-ID"))
		require.Contains(t, w.Body.String(), `"model":"chat-pro"`)
		require.Contains(t, w.Body.String(), "hello from chat-pro")
		for _, secret := range []string{"gpt-5.4", "chatcmpl-fixture", "provider-fingerprint", "provider-reasoning"} {
			require.NotContains(t, w.Body.String(), secret)
		}
	}
	var receiptTrace, providerRequest string
	var charged float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT gateway_trace_id::text, upstream_request_id, balance_cost
		FROM usage_billing_settlements WHERE api_key_id = $1 AND request_id = $2
	`, key.ID, billingID).Scan(&receiptTrace, &providerRequest, &charged))
	require.Equal(t, trace, receiptTrace)
	require.Equal(t, "provider-trace-fixture", providerRequest)
	require.Positive(t, charged)
	require.Equal(t, http.StatusConflict, request(body, suffix).Code)
	require.Empty(t, observations)
	if private {
		require.Equal(t, http.StatusNotFound, request(strings.Replace(body, publicModel, sentModel, 1), uuid.NewString()).Code)
		require.Equal(t, http.StatusBadRequest, request(strings.Replace(body, `"messages":`, `"stream":true,"tools":[],"messages":`, 1), uuid.NewString()).Code)
		require.Empty(t, observations)
		errorID := uuid.NewString()
		errorBody := strings.Replace(body, `"hello"`, `"fixture-error"`, 1)
		failed := request(errorBody, errorID)
		require.Equal(t, http.StatusBadGateway, failed.Code, failed.Body.String())
		require.Empty(t, failed.Header().Get("X-Provider-Model"))
		require.NotContains(t, failed.Body.String(), "provider")
		require.NotContains(t, failed.Body.String(), sentModel)
		require.Len(t, observations, 1)
		<-observations
		require.Equal(t, http.StatusConflict, request(errorBody, errorID).Code)
		require.Empty(t, observations)
		var count int
		require.NoError(t, integrationDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM usage_billing_settlements WHERE api_key_id = $1`, key.ID).Scan(&count))
		require.Equal(t, 1, count)
	}
}
