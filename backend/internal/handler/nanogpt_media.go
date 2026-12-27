package handler

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/config"
	pkghttputil "github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/Wei-Shaw/sub2api/internal/pkg/privatechat"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (h *OpenAIGatewayHandler) NanoGPTCreateMedia(c *gin.Context, video bool) {
	key, subject, ok := h.nanoGPTMediaKey(c)
	if !ok {
		return
	}
	streamStarted := false
	defer h.recoverResponsesPanic(c, &streamStarted)
	log := requestLogger(c, "handler.nanogpt_media", zap.Int64("api_key_id", key.ID))
	if !h.ensureResponsesDependencies(c, log) {
		return
	}
	if !service.GroupAllowsImageGeneration(key.Group) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "Media generation is disabled for this group.")
		return
	}
	mimeType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if mimeType != "application/json" {
		h.errorResponse(c, http.StatusUnsupportedMediaType, "invalid_request_error", "Use application/json.")
		return
	}
	body, err := pkghttputil.ReadRequestBodyWithPrealloc(c.Request)
	if err != nil {
		if !handleRequestBodyReadError(c, log, err) {
			h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Unable to read the request.")
		}
		return
	}
	in, err := service.ParseNanoGPTMediaRequest(body, video)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", err.Error())
		return
	}
	if h.cfg.Billing.PrivateModelIdentityEnabled() && !h.cfg.Billing.AllowsPrivateModelAlias(in.Model) {
		h.errorResponse(c, http.StatusNotFound, "not_found_error", "This model alias is unavailable.")
		return
	}
	requestUUID, err := uuid.Parse(c.GetHeader("Idempotency-Key"))
	if err != nil || requestUUID == uuid.Nil {
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "Provide a nonzero UUID in Idempotency-Key.")
		return
	}
	requestID := "prepaid:" + requestUUID.String()
	ctx := service.WithOpenAIProfitControlSuppressed(c.Request.Context())
	if video {
		replay, err := h.gatewayService.ReplayNanoGPTVideo(ctx, c, key, requestID, in.BillingFingerprint(video))
		if err != nil {
			h.writeNanoGPTMediaError(c, err)
			return
		}
		if replay != nil {
			h.writeNanoGPTJSON(c, replay)
			return
		}
	}
	if err := h.gatewayService.CheckPrepaidChatRetry(ctx, service.PrepaidUsageKey{
		APIKeyID: key.ID, RequestID: requestID, PayloadHash: in.BillingFingerprint(video),
	}, subject.UserID); err != nil {
		h.writeNanoGPTMediaError(c, err)
		return
	}
	setOpsRequestContext(c, in.Model, false)
	setOpsEndpointContext(c, "", int16(service.RequestTypeSync))
	if decision := h.checkSecurityAudit(c, log, key, subject, service.ContentModerationProtocolOpenAIImages, in.Model, body); decision != nil && !decision.AllowNextStage {
		h.openAISecurityAuditError(c, decision)
		return
	}
	userRelease, ok := h.acquireResponsesUserSlot(c, subject.UserID, subject.Concurrency, false, &streamStarted, log)
	if !ok {
		return
	}
	if userRelease != nil {
		defer userRelease()
	}
	mediaRelease, ok := h.acquireImageGenerationSlot(c, false)
	if !ok {
		return
	}
	if mediaRelease != nil {
		defer mediaRelease()
	}
	if err := h.billingCacheService.CheckBillingEligibility(ctx, key.User, key, key.Group, nil, service.PlatformNanoGPT); err != nil {
		status, code, message, retryAfter := billingErrorDetails(err)
		if retryAfter > 0 {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
		}
		h.errorResponse(c, status, code, message)
		return
	}
	routeModel := in.Model
	if resolved, ok := service.ResolvedUpstreamModelFromContext(ctx); ok {
		routeModel = resolved
	}
	mapping, _ := h.gatewayService.ResolveChannelMappingAndRestrict(ctx, key.GroupID, routeModel)
	routeModel = openAIChannelForwardModel(mapping, routeModel)
	selection, _, err := h.gatewayService.SelectAccountWithSchedulerForCapability(ctx, key.GroupID, "", "", routeModel, nil,
		service.OpenAIUpstreamTransportAny, service.OpenAIEndpointCapabilityNanoGPTMedia, false, false, false, service.PlatformNanoGPT)
	if err != nil || selection == nil || selection.Account == nil {
		h.errorResponse(c, http.StatusServiceUnavailable, "service_error", "No media account is available.")
		return
	}
	if rejectSelectedAccountIfModerated(c, selection.Account.ID, selectionReleaseFunc(selection), h.openAISecurityAuditError) {
		return
	}
	accountRelease, status := h.acquireResponsesAccountSlot(c, key.GroupID, "", selection, false, &streamStarted, log)
	if status != openAISlotAcquireOK {
		return
	}
	if accountRelease != nil {
		defer accountRelease()
	}
	setOpsSelectedAccount(c, selection.Account.ID, selection.Account.Platform)
	result, err := h.gatewayService.CreateNanoGPTMedia(ctx, c, key, selection.Account, h.apiKeyService, requestID, in, routeModel, video)
	if err != nil {
		log.Warn("nanogpt_media.create_failed", zap.Error(err))
		h.writeNanoGPTMediaError(c, err)
		return
	}
	h.writeNanoGPTJSON(c, result)
}

func (h *OpenAIGatewayHandler) NanoGPTVideo(c *gin.Context, content bool) {
	key, subject, ok := h.nanoGPTMediaKey(c)
	if !ok {
		return
	}
	streamStarted := false
	defer h.recoverResponsesPanic(c, &streamStarted)
	log := requestLogger(c, "handler.nanogpt_video", zap.Int64("api_key_id", key.ID))
	if !h.ensureResponsesDependencies(c, log) {
		return
	}
	userRelease, ok := h.acquireResponsesUserSlot(c, subject.UserID, subject.Concurrency, false, &streamStarted, log)
	if !ok {
		return
	}
	if userRelease != nil {
		defer userRelease()
	}
	view, file, err := h.gatewayService.NanoGPTVideo(c.Request.Context(), c, key, h.apiKeyService, c.Param("request_id"), content)
	if err != nil {
		log.Warn("nanogpt_media.lookup_failed", zap.Error(err))
		h.writeNanoGPTMediaError(c, err)
		return
	}
	if file == nil {
		h.writeNanoGPTJSON(c, view)
		return
	}
	defer file.Body.Close()
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", file.Header.Get("Content-Type"))
	c.Header("X-Content-Type-Options", "nosniff")
	if file.ContentLength >= 0 {
		c.Header("Content-Length", strconv.FormatInt(file.ContentLength, 10))
	}
	if file.StatusCode == http.StatusPartialContent {
		c.Header("Content-Range", file.Header.Get("Content-Range"))
	}
	c.Set(privatechat.VideoReadyKey, true)
	c.Status(file.StatusCode)
	_, _ = io.Copy(c.Writer, file.Body)
}

func (h *OpenAIGatewayHandler) nanoGPTMediaKey(c *gin.Context) (*service.APIKey, middleware.AuthSubject, bool) {
	key, ok := middleware.GetAPIKeyFromContext(c)
	subject, auth := middleware.GetAuthSubjectFromContext(c)
	if !ok || !auth || key.User == nil {
		h.errorResponse(c, http.StatusUnauthorized, "authentication_error", "Invalid API key.")
		return nil, subject, false
	}
	if key.IsExpired() || key.Status == service.StatusAPIKeyExpired {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "The API key has expired.")
		return nil, subject, false
	}
	if h.cfg == nil || h.cfg.RunMode == config.RunModeSimple || key.Group == nil || key.Group.IsSubscriptionType() ||
		(key.Group.Platform != service.PlatformNanoGPT && (key.Group.Platform != service.PlatformComposite ||
			(c.Request.Method == http.MethodPost && effectiveAPIKeyPlatform(c, key) != service.PlatformNanoGPT))) {
		h.errorResponse(c, http.StatusForbidden, "permission_error", "NanoGPT media requires a NanoGPT balance route.")
		return nil, subject, false
	}
	return key, subject, true
}

func (h *OpenAIGatewayHandler) writeNanoGPTJSON(c *gin.Context, payload any) {
	c.Set(privatechat.ResponseReadyKey, true)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, payload)
}

func (h *OpenAIGatewayHandler) writeNanoGPTMediaError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrNanoGPTVideoNotFound):
		h.errorResponse(c, http.StatusNotFound, "not_found_error", "Video not found.")
	case errors.Is(err, service.ErrNanoGPTVideoPending):
		h.errorResponse(c, http.StatusConflict, "video_pending", "Video is still processing.")
	case errors.Is(err, service.ErrNanoGPTMediaPricing):
		h.errorResponse(c, http.StatusBadRequest, "invalid_request_error", "This request has no available media price.")
	case errors.Is(err, service.ErrPrepaidRequestExists), errors.Is(err, service.ErrPrepaidRequestConflict), errors.Is(err, service.ErrInsufficientBalance):
		h.writePrepaidChatError(c, err)
	default:
		h.errorResponse(c, http.StatusBadGateway, "service_error", "The service could not complete this request.")
	}
}
