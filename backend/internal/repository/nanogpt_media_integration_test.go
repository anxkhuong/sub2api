//go:build integration

package repository

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/server/routes"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestNanoGPTMediaNative(t *testing.T) {
	testNanoGPTMedia(t, service.PlatformNanoGPT)
}

func TestNanoGPTMediaComposite(t *testing.T) {
	testNanoGPTMedia(t, service.PlatformComposite)
}

func testNanoGPTMedia(t *testing.T, platform string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	client := testEntClient(t)
	suffix := uuid.NewString()
	user := mustCreateUser(t, client, &service.User{Email: suffix + "@example.test", Balance: 1})
	group := mustCreateGroup(t, client, &service.Group{Name: "media-" + suffix, Platform: platform, RateMultiplier: 1})
	groupRow, err := client.Group.UpdateOneID(group.ID).SetAllowImageGeneration(true).Save(ctx)
	require.NoError(t, err)
	require.True(t, groupRow.AllowImageGeneration)
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, GroupID: &group.ID, Key: "sk-media-" + suffix})
	siblingKey := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, GroupID: &group.ID, Key: "sk-media-sibling-" + suffix})
	const imageModel = "private-image-vendor"
	const videoModel = "private-video-vendor"
	const fixturePNG = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aL3sAAAAASUVORK5CYII="
	videoDuration := `"5s"`
	if platform == service.PlatformComposite {
		videoDuration = "5"
	}
	var imageCalls, createCalls, statusCalls, downloadCalls, fallbackCalls atomic.Int64
	var complete atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Provider-Model", videoModel)
		w.Header().Set("X-Request-ID", "internal-nano-request")
		w.Header().Set("Content-Type", "application/json")
		assert.Empty(t, r.Header.Get("X-Provider"))
		assert.Empty(t, r.Header.Get("X-Model"))
		assert.Empty(t, r.Header.Get("X-Billing-Mode"))
		if r.Method == http.MethodPost {
			assert.Equal(t, "Bearer nano-fixture", r.Header.Get("Authorization"))
			var held float64
			var state string
			err := integrationDB.QueryRowContext(r.Context(), `
				SELECT held_amount, state FROM prepaid_usage_requests
				WHERE api_key_id = $1 AND gateway_trace_id = $2::uuid
			`, key.ID, r.Header.Get("X-Client-Request-ID")).Scan(&held, &state)
			assert.NoError(t, err)
			assert.Equal(t, "held", state)
			body, _ := io.ReadAll(r.Body)
			switch r.URL.Path {
			case "/v1/images/generations":
				imageCalls.Add(1)
				assert.Equal(t, imageModel, gjson.GetBytes(body, "model").String())
				assert.Equal(t, "b64_json", gjson.GetBytes(body, "response_format").String())
				assert.InDelta(t, 0.5, held, 1e-8)
				if gjson.GetBytes(body, "prompt").String() == "upstream reject" {
					w.WriteHeader(http.StatusTooManyRequests)
					fmt.Fprintf(w, `{"error":"%s"}`, imageModel)
					return
				}
				fmt.Fprintf(w, `{"created":1,"model":"%s","data":[{"b64_json":"%s","url":"https://example.test/internal"}]}`, imageModel, fixturePNG)
			case "/api/generate-video":
				createCalls.Add(1)
				assert.Equal(t, videoModel, gjson.GetBytes(body, "model").String())
				assert.Equal(t, videoDuration, gjson.GetBytes(body, "duration").Raw)
				assert.InDelta(t, 0.75, held, 1e-8)
				prompt := gjson.GetBytes(body, "prompt").String()
				if prompt == "interrupted" {
					panic(http.ErrAbortHandler)
				}
				fmt.Fprintf(w, `{"runId":"vid_%s","status":"pending","model":"%s"}`, prompt, videoModel)
			default:
				t.Errorf("unexpected NanoGPT POST path %s", r.URL.Path)
				http.NotFound(w, r)
			}
			return
		}
		assert.Equal(t, "nano-fixture", r.Header.Get("X-API-Key"))
		assert.Empty(t, r.Header.Get("Authorization"))
		switch r.URL.Path {
		case "/api/video/status":
			statusCalls.Add(1)
			run := r.URL.Query().Get("requestId")
			switch {
			case run == "vid_failure":
				fmt.Fprintf(w, `{"requestId":"%s","data":{"status":"FAILED","error":"%s"}}`, run, videoModel)
			case run == "vid_external":
				fmt.Fprintf(w, `{"requestId":"%s","data":{"status":"COMPLETED","output":{"video":{"url":"https://example.test/video.mp4"}}}}`, run)
			case complete.Load():
				fmt.Fprintf(w, `{"requestId":"%s","data":{"status":"COMPLETED","output":{"video":{"url":"/api/generate-video/content?runId=%s&model=%s&variant=video&sig=private-signature"}}}}`, run, run, videoModel)
			default:
				fmt.Fprintf(w, `{"requestId":"%s","data":{"status":"IN_PROGRESS"}}`, run)
			}
		case "/api/generate-video/content":
			downloadCalls.Add(1)
			assert.Equal(t, "vid_success", r.URL.Query().Get("runId"))
			assert.Equal(t, videoModel, r.URL.Query().Get("model"))
			assert.Empty(t, r.URL.Query().Get("sig"))
			w.Header().Set("Content-Type", "video/mp4")
			w.Header().Set("Content-Disposition", `attachment; filename="private-video-vendor.mp4"`)
			if r.Header.Get("Range") == "bytes=0-3" {
				w.Header().Set("Content-Range", "bytes 0-3/8")
				w.WriteHeader(http.StatusPartialContent)
				_, _ = io.WriteString(w, "test")
				return
			}
			_, _ = io.WriteString(w, "testdata")
		default:
			t.Errorf("unexpected NanoGPT GET path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()
	account := mustCreateAccount(t, client, &service.Account{
		Name: "nano-media-" + suffix, Platform: service.PlatformNanoGPT, Type: service.AccountTypeAPIKey, Priority: 1,
		Credentials: map[string]any{"base_url": upstream.URL + "/api/v1", "api_key": "nano-fixture",
			"model_mapping": map[string]any{"picture-pro": imageModel, "video-pro": videoModel, imageModel: imageModel, videoModel: videoModel}},
	})
	mustBindAccountToGroup(t, client, account.ID, group.ID, 1)
	fallback := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fallbackCalls.Add(1)
		http.Error(w, "Unexpected fallback", http.StatusBadGateway)
	}))
	defer fallback.Close()
	backupAccount := mustCreateAccount(t, client, &service.Account{
		Name: "nano-media-fallback-" + suffix, Platform: service.PlatformNanoGPT, Type: service.AccountTypeAPIKey, Priority: 20,
		Credentials: map[string]any{"base_url": fallback.URL + "/api/v1", "api_key": "nano-fallback",
			"model_mapping": map[string]any{"picture-pro": imageModel, "video-pro": videoModel, imageModel: imageModel, videoModel: videoModel}},
	})
	mustBindAccountToGroup(t, client, backupAccount.ID, group.ID, 20)

	cfg := &config.Config{RunMode: config.RunModeStandard, Billing: config.BillingConfig{DurablePrepaid: true, PrivateModelAliases: []string{"picture-pro", "video-pro"}}}
	cfg.Default.RateMultiplier = 1
	cfg.Gateway.MaxBodySize = 1 << 20
	cfg.Gateway.MaxAccountSwitches = 1
	cfg.Security.URLAllowlist.AllowInsecureHTTP, cfg.Security.URLAllowlist.AllowPrivateHosts = true, true
	cfg.Security.ResponseHeaders.Enabled = true
	cfg.Security.ResponseHeaders.AdditionalAllowed = []string{"X-Provider-Model", "X-Request-ID", "Content-Disposition"}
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
	channelRepo := NewChannelRepository(integrationDB)
	imagePrice, videoPrice := 0.25, 0.15
	videoMode := service.BillingModeVideo
	if platform == service.PlatformComposite {
		videoMode, videoPrice = service.BillingModePerRequest, 0.75
	}
	require.NoError(t, channelRepo.Create(ctx, &service.Channel{
		Name: "nano-media-" + suffix, Status: service.StatusActive, GroupIDs: []int64{group.ID},
		BillingModelSource: service.BillingModelSourceRequested,
		ModelPricing: []service.ChannelModelPricing{
			{Platform: service.PlatformNanoGPT, Models: []string{"picture-pro"}, BillingMode: service.BillingModeImage, PerRequestPrice: &imagePrice},
			{Platform: service.PlatformNanoGPT, Models: []string{"video-pro"}, BillingMode: videoMode, PerRequestPrice: &videoPrice},
		},
	}))
	channelService := service.NewChannelService(channelRepo, groups, nil, nil, nil)
	pricingResolver := service.NewModelPricingResolver(channelService, billing)
	gatewayService := service.NewOpenAIGatewayService(accountRepo, NewUsageLogRepository(client, integrationDB),
		NewUsageBillingRepository(client, integrationDB), users, nil, nil, nil, cfg, nil, concurrency,
		billing, nil, cache, transport, deferred, nil, nil, pricingResolver, channelService, nil, nil, nil)
	entry := handler.NewOpenAIGatewayHandler(gatewayService, concurrency, cache, keys, nil, nil, nil, nil, cfg)
	router := gin.New()
	router.Use(middleware.RequestLogger())
	routeRepo := NewCompositeModelRouteRepository(client)
	if platform == service.PlatformComposite {
		for alias, model := range map[string]string{"picture-pro": imageModel, "video-pro": videoModel} {
			require.NoError(t, routeRepo.Create(ctx, &service.CompositeModelRoute{
				GroupID: group.ID, PublicModel: alias, TargetPlatform: service.PlatformNanoGPT, UpstreamModel: model,
				MatchType: service.CompositeRouteMatchExact, Endpoint: service.CompositeRouteEndpointAny, Enabled: true,
			}))
		}
	}
	routes.RegisterGatewayRoutes(router, &handler.Handlers{Gateway: &handler.GatewayHandler{}, OpenAIGateway: entry,
		AsyncImage: handler.NewAsyncImageHandler(nil, nil)}, middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg),
		keys, nil, nil, nil, service.NewCompositeRouteResolver(routeRepo), cfg)
	request := func(method, path, token, id, body, byteRange string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", id)
		req.Header.Set("X-Provider", "request-override")
		req.Header.Set("X-Model", "request-override")
		req.Header.Set("X-Billing-Mode", "request-override")
		req.Header.Set("Range", byteRange)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		for _, secret := range []string{imageModel, videoModel, "internal-nano-request", "nano-fixture", "private-signature", "https://example.test", "vid_success"} {
			assert.NotContains(t, w.Body.String(), secret)
			assert.NotContains(t, fmt.Sprint(w.Header()), secret)
		}
		return w
	}
	assertWallet := func(balance, frozen, charged float64, receipts int) {
		t.Helper()
		var actualBalance, actualFrozen, actualCharged float64
		var actualReceipts int
		require.NoError(t, integrationDB.QueryRowContext(ctx, `
			SELECT u.balance, u.frozen_balance, count(s.request_id), COALESCE(sum(s.balance_cost), 0)
			FROM users u LEFT JOIN usage_billing_settlements s ON s.user_id = u.id WHERE u.id = $1 GROUP BY u.id
		`, user.ID).Scan(&actualBalance, &actualFrozen, &actualReceipts, &actualCharged))
		require.InDelta(t, balance, actualBalance, 1e-8)
		require.InDelta(t, frozen, actualFrozen, 1e-8)
		require.InDelta(t, charged, actualCharged, 1e-8)
		require.Equal(t, receipts, actualReceipts)
	}
	imageID := uuid.NewString()
	imageBody := `{"model":"picture-pro","prompt":"sky","n":2}`
	res := request(http.MethodPost, "/v1/images/generations", key.Key, imageID, imageBody, "")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	require.Equal(t, fixturePNG, gjson.Get(res.Body.String(), "data.0.b64_json").String())
	require.False(t, gjson.Get(res.Body.String(), "model").Exists())
	res = request(http.MethodPost, "/v1/images/generations", key.Key, imageID, imageBody, "")
	require.Equal(t, http.StatusConflict, res.Code, res.Body.String())
	require.EqualValues(t, 1, imageCalls.Load())
	assertWallet(0.75, 0, 0.25, 1)

	createVideo := func(id, prompt string) *httptest.ResponseRecorder {
		return request(http.MethodPost, "/v1/videos", key.Key, id, fmt.Sprintf(`{"model":"video-pro","prompt":"%s","duration":%s}`, prompt, videoDuration), "")
	}
	videoID := uuid.NewString()
	res = createVideo(videoID, "failure")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	jobPath := "/v1/videos/" + gjson.Get(res.Body.String(), "id").String()
	assertWallet(0, 0.75, 0.25, 1)
	for i := 0; i < 2; i++ {
		res = request(http.MethodGet, jobPath, key.Key, "", "", "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		require.Equal(t, "failed", gjson.Get(res.Body.String(), "status").String())
	}
	require.EqualValues(t, 1, statusCalls.Load())
	assertWallet(0.75, 0, 0.25, 1)

	videoID = uuid.NewString()
	res = createVideo(videoID, "success")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	jobID := gjson.Get(res.Body.String(), "id").String()
	require.True(t, strings.HasPrefix(jobID, service.NanoGPTVideoIDPrefix))
	require.Equal(t, "video-pro", gjson.Get(res.Body.String(), "model").String())
	require.Equal(t, "queued", gjson.Get(res.Body.String(), "status").String())
	res = createVideo(videoID, "success")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	require.Equal(t, jobID, gjson.Get(res.Body.String(), "id").String())
	res = createVideo(videoID, "different")
	require.Equal(t, http.StatusConflict, res.Code, res.Body.String())
	require.EqualValues(t, 2, createCalls.Load())
	assertWallet(0, 0.75, 0.25, 1)
	jobPath = "/v1/videos/" + jobID
	res = request(http.MethodGet, jobPath, siblingKey.Key, "", "", "")
	require.Equal(t, http.StatusNotFound, res.Code, res.Body.String())
	require.EqualValues(t, 1, statusCalls.Load())
	res = request(http.MethodGet, jobPath, key.Key, "", "", "")
	require.Equal(t, "in_progress", gjson.Get(res.Body.String(), "status").String())
	res = request(http.MethodGet, jobPath+"/content", key.Key, "", "", "")
	require.Equal(t, http.StatusConflict, res.Code, res.Body.String())
	require.Zero(t, downloadCalls.Load())
	assertWallet(0, 0.75, 0.25, 1)

	complete.Store(true)
	var polls sync.WaitGroup
	for i := 0; i < 2; i++ {
		polls.Add(1)
		go func() {
			defer polls.Done()
			result := request(http.MethodGet, jobPath, key.Key, "", "", "")
			assert.Equal(t, http.StatusOK, result.Code, result.Body.String())
			assert.Equal(t, "completed", gjson.Get(result.Body.String(), "status").String())
			assert.Equal(t, jobPath+"/content", gjson.Get(result.Body.String(), "content_url").String())
		}()
	}
	polls.Wait()
	res = request(http.MethodGet, jobPath+"/content", key.Key, "", "", "bytes=0-3")
	require.Equal(t, http.StatusPartialContent, res.Code, res.Body.String())
	require.Equal(t, "test", res.Body.String())
	require.Equal(t, "video/mp4", res.Header().Get("Content-Type"))
	require.Equal(t, "bytes 0-3/8", res.Header().Get("Content-Range"))
	require.Empty(t, res.Header().Get("Content-Disposition"))
	require.EqualValues(t, 1, downloadCalls.Load())
	res = createVideo(videoID, "success")
	require.Equal(t, "completed", gjson.Get(res.Body.String(), "status").String())
	assertWallet(0, 0, 1, 2)
	var trace, providerID string
	require.NoError(t, integrationDB.QueryRowContext(ctx, `
		SELECT gateway_trace_id::text, upstream_request_id FROM usage_billing_settlements WHERE api_key_id = $1 AND request_id = $2
	`, key.ID, "prepaid:"+videoID).Scan(&trace, &providerID))
	require.Equal(t, service.NanoGPTVideoIDPrefix+trace, jobID)
	require.Equal(t, "internal-nano-request", providerID)
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		var records, imageCount, videoCount int
		var imageTier string
		err := integrationDB.QueryRowContext(ctx, `
			SELECT count(*), COALESCE(sum(image_count), 0), COALESCE(sum(video_count), 0), COALESCE(max(image_size), '')
			FROM usage_logs WHERE api_key_id = $1
		`, key.ID).Scan(&records, &imageCount, &videoCount, &imageTier)
		assert.NoError(collect, err)
		assert.Equal(collect, 2, records)
		assert.Equal(collect, 1, imageCount)
		assert.Equal(collect, 1, videoCount)
		assert.Equal(collect, "1K", imageTier)
	}, 3*time.Second, 30*time.Millisecond)

	_, err = integrationDB.ExecContext(ctx, "UPDATE users SET balance = 1 WHERE id = $1", user.ID)
	require.NoError(t, err)
	require.NoError(t, cache.InvalidateUserBalance(ctx, user.ID))
	res = createVideo(uuid.NewString(), "external")
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	jobPath = "/v1/videos/" + gjson.Get(res.Body.String(), "id").String()
	res = request(http.MethodGet, jobPath, key.Key, "", "", "")
	require.Equal(t, http.StatusBadGateway, res.Code, res.Body.String())
	require.EqualValues(t, 1, downloadCalls.Load())
	assertWallet(0.25, 0.75, 1, 2)

	_, err = integrationDB.ExecContext(ctx, "UPDATE users SET balance = 1 WHERE id = $1", user.ID)
	require.NoError(t, err)
	require.NoError(t, cache.InvalidateUserBalance(ctx, user.ID))
	rejectedID := uuid.NewString()
	for _, code := range []int{http.StatusBadGateway, http.StatusConflict} {
		res = request(http.MethodPost, "/v1/images/generations", key.Key, rejectedID, `{"model":"picture-pro","prompt":"upstream reject","n":2}`, "")
		require.Equal(t, code, res.Code, res.Body.String())
	}
	require.EqualValues(t, 2, imageCalls.Load())
	assertWallet(0.5, 1.25, 1, 2)

	_, err = integrationDB.ExecContext(ctx, "UPDATE users SET balance = 1 WHERE id = $1", user.ID)
	require.NoError(t, err)
	require.NoError(t, cache.InvalidateUserBalance(ctx, user.ID))
	videoID = uuid.NewString()
	for _, code := range []int{http.StatusBadGateway, http.StatusConflict} {
		res = createVideo(videoID, "interrupted")
		require.Equal(t, code, res.Code, res.Body.String())
	}
	require.EqualValues(t, 4, createCalls.Load())
	require.Zero(t, fallbackCalls.Load())
	assertWallet(0.25, 2, 1, 2)
}
