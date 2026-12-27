package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	OpenAIEndpointCapabilityNanoGPTMedia OpenAIEndpointCapability = "nanogpt_media"
	NanoGPTVideoIDPrefix                                          = "nano_video_"
	nanoGPTImagesPath                                             = "/v1/images/generations"
	nanoGPTVideoCreatePath                                        = "/api/generate-video"
	nanoGPTVideoStatusPath                                        = "/api/video/status"
	nanoGPTVideoContentPath                                       = "/api/generate-video/content"
)

var (
	ErrNanoGPTVideoNotFound = infraerrors.NotFound("NANOGPT_VIDEO_NOT_FOUND", "Video not found")
	ErrNanoGPTVideoPending  = infraerrors.Conflict("NANOGPT_VIDEO_PENDING", "The video is still processing")
	ErrNanoGPTMediaPricing  = infraerrors.BadRequest("NANOGPT_MEDIA_UNPRICED", "This model has no configured media price")
)

type NanoGPTVideoJob struct {
	GroupID           int64   `json:"group_id"`
	RunID             string  `json:"run_id"`
	PublicModel       string  `json:"public_model"`
	UpstreamRequestID string  `json:"upstream_request_id"`
	Resolution        string  `json:"resolution"`
	Seconds           int     `json:"seconds"`
	BaseCost          float64 `json:"base_cost"`
}

type NanoGPTVideoRecord struct {
	Hold      PrepaidUsageReservation
	State     string
	Job       NanoGPTVideoJob
	CreatedAt time.Time
}

type NanoGPTVideoRepository interface {
	StoreNanoGPTVideo(context.Context, PrepaidUsageReservation, NanoGPTVideoJob) error
	LoadNanoGPTVideo(context.Context, int64, int64, string, string) (*NanoGPTVideoRecord, error)
	ReleaseNanoGPTVideoHold(context.Context, PrepaidUsageReservation) error
}

func (c *UsageBillingLaneCombiner) StoreNanoGPTVideo(ctx context.Context, hold PrepaidUsageReservation, job NanoGPTVideoJob) error {
	if repo, ok := c.repo.(NanoGPTVideoRepository); ok {
		return repo.StoreNanoGPTVideo(ctx, hold, job)
	}
	return ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) LoadNanoGPTVideo(ctx context.Context, keyID, userID int64, traceID, requestID string) (*NanoGPTVideoRecord, error) {
	if repo, ok := c.repo.(NanoGPTVideoRepository); ok {
		return repo.LoadNanoGPTVideo(ctx, keyID, userID, traceID, requestID)
	}
	return nil, ErrPrepaidUsageUnavailable
}

func (c *UsageBillingLaneCombiner) ReleaseNanoGPTVideoHold(ctx context.Context, hold PrepaidUsageReservation) error {
	if repo, ok := c.repo.(NanoGPTVideoRepository); ok {
		return repo.ReleaseNanoGPTVideoHold(ctx, hold)
	}
	return ErrPrepaidUsageUnavailable
}

type NanoGPTMediaRequest struct {
	Model, Prompt string
	Size          string
	Count         int
	Seconds       int
	body          map[string]json.RawMessage
}

// ParseNanoGPTMediaRequest accepts text generation controls with a known unit
// count. Provider selection, remote inputs and billing overrides stay private.
func ParseNanoGPTMediaRequest(body []byte, video bool) (NanoGPTMediaRequest, error) {
	var in NanoGPTMediaRequest
	if json.Unmarshal(body, &in.body) != nil {
		return in, errors.New("Expected a JSON object")
	}
	for name, raw := range in.body {
		var value string
		switch name {
		case "model", "prompt", "size", "quality", "response_format", "resolution", "aspect_ratio":
			var text *string
			if json.Unmarshal(raw, &text) != nil || text == nil {
				return in, fmt.Errorf("%s must be a string", name)
			}
			value = strings.TrimSpace(*text)
		case "duration", "seconds":
			if !video || in.Seconds != 0 {
				return in, errors.New("Provide one positive duration in seconds for video")
			}
			var text string
			if json.Unmarshal(raw, &text) == nil {
				value = strings.TrimSpace(text)
			} else if name == "duration" {
				value = string(raw)
			}
			seconds, err := strconv.Atoi(strings.TrimSuffix(value, "s"))
			if err != nil || seconds < 1 {
				return in, errors.New("Provide one positive duration in seconds for video")
			}
			in.Seconds = seconds
			continue
		case "n":
			if video || json.Unmarshal(raw, &in.Count) != nil || in.Count < 1 || in.Count > 4 {
				return in, errors.New("n must be between 1 and 4 for an image request")
			}
			continue
		default:
			return in, errors.New("Unsupported media request field")
		}
		switch name {
		case "model":
			in.Model = value
		case "prompt":
			in.Prompt = value
		case "size", "quality", "response_format":
			if video || (name == "response_format" && value != "b64_json") {
				return in, errors.New("Image generation returns b64_json")
			}
			if name == "size" {
				in.Size = value
			}
		case "resolution", "aspect_ratio":
			if !video {
				return in, errors.New("Unsupported image request field")
			}
			if name == "resolution" {
				in.Size = value
			}
		}
	}
	if in.Model == "" || in.Prompt == "" || (video && in.Seconds == 0) {
		return in, errors.New("A model and prompt are required, along with duration for video")
	}
	if in.Count == 0 {
		in.Count = 1
	}
	return in, nil
}

func (in NanoGPTMediaRequest) BillingFingerprint(video bool) string {
	canonical, _ := json.Marshal(in.body)
	return HashUsageRequestPayload(append([]byte(strconv.FormatBool(video)+":"), canonical...))
}

type NanoGPTVideoView struct {
	ID         string `json:"id"`
	Model      string `json:"model"`
	Status     string `json:"status"`
	ContentURL string `json:"content_url,omitempty"`
}

type nanoGPTImage struct {
	Base64 string `json:"b64_json"`
}

type nanoGPTImageResponse struct {
	Created int64          `json:"created"`
	Data    []nanoGPTImage `json:"data"`
}

func (s *OpenAIGatewayService) CreateNanoGPTMedia(ctx context.Context, c *gin.Context, key *APIKey, account *Account,
	quota APIKeyQuotaUpdater, requestID string, in NanoGPTMediaRequest, routeModel string, video bool,
) (any, error) {
	if !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityNanoGPTMedia) {
		return nil, ErrPrepaidUsageUnavailable
	}
	model := account.GetMappedModel(routeModel)
	price, err := s.quoteNanoGPTMedia(ctx, key, in, model, video)
	if err != nil {
		return nil, err
	}
	repo, ok := s.usageBillingRepo.(PrepaidUsageRepository)
	if !ok {
		return nil, ErrPrepaidUsageUnavailable
	}
	videoRepo, hasVideo := s.usageBillingRepo.(NanoGPTVideoRepository)
	if video && !hasVideo {
		return nil, ErrPrepaidUsageUnavailable
	}
	hold := PrepaidUsageReservation{Key: PrepaidUsageKey{APIKeyID: key.ID, RequestID: requestID, PayloadHash: in.BillingFingerprint(video)},
		UserID: key.UserID, AccountID: account.ID, Model: model, Amount: price.ActualCost, GatewayTraceID: uuid.NewString()}
	in.body["model"], _ = json.Marshal(model)
	path := nanoGPTVideoCreatePath
	if !video {
		path = nanoGPTImagesPath
		in.body["response_format"] = json.RawMessage(`"b64_json"`)
	}
	requestBody, err := json.Marshal(in.body)
	if err != nil {
		return nil, err
	}
	req, err := s.newNanoGPTMediaRequest(ctx, account, http.MethodPost, path, nil, requestBody)
	if err != nil {
		return nil, err
	}
	if err := repo.ReservePrepaidUsage(ctx, hold); err != nil {
		return nil, err
	}
	s.setNanoGPTMediaTrace(c, hold)
	req.Header.Set("X-Client-Request-ID", hold.GatewayTraceID)
	cacheCtx, cancelCache := detachedBillingContext(ctx)
	s.invalidatePrepaidBalance(cacheCtx, hold.UserID)
	cancelCache()
	started := time.Now()
	body, upstreamID, err := s.readNanoGPTMedia(c, req, account, path)
	logger.FromContext(ctx).Info("NanoGPT media upstream", zap.String("gateway_trace_id", hold.GatewayTraceID),
		zap.String("upstream_request_id", upstreamID), zap.Int64("account_id", account.ID))
	if err != nil {
		return nil, err
	}
	if video {
		var submitted struct {
			RunID  string `json:"runId"`
			Status string `json:"status"`
		}
		if json.Unmarshal(body, &submitted) != nil || !strings.HasPrefix(submitted.RunID, "vid_") ||
			validateUpstreamPathSegment("video job", submitted.RunID) != nil || len(submitted.RunID) > 128 || submitted.Status != "pending" {
			return nil, ErrPrepaidUsageUnavailable
		}
		job := NanoGPTVideoJob{GroupID: *key.GroupID, RunID: submitted.RunID, PublicModel: in.Model,
			UpstreamRequestID: upstreamID, Resolution: in.Size, Seconds: in.Seconds, BaseCost: price.TotalCost}
		storeCtx, cancel := detachedBillingContext(ctx)
		defer cancel()
		if err := videoRepo.StoreNanoGPTVideo(storeCtx, hold, job); err != nil {
			return nil, err
		}
		return NanoGPTVideoView{ID: NanoGPTVideoIDPrefix + hold.GatewayTraceID, Model: in.Model, Status: "queued"}, nil
	}
	var output nanoGPTImageResponse
	if json.Unmarshal(body, &output) != nil || len(output.Data) == 0 || len(output.Data) > in.Count {
		return nil, ErrPrepaidUsageUnavailable
	}
	outputSizes := make([]string, 0, len(output.Data))
	for _, image := range output.Data {
		if image.Base64 == "" {
			return nil, ErrPrepaidUsageUnavailable
		}
		if _, err := io.Copy(io.Discard, base64.NewDecoder(base64.StdEncoding, strings.NewReader(image.Base64))); err != nil {
			return nil, ErrPrepaidUsageUnavailable.WithCause(err)
		}
		outputSizes = append(outputSizes, detectOpenAIImageResultSize(image.Base64))
	}
	price.TotalCost *= float64(len(output.Data)) / float64(in.Count)
	price.ActualCost *= float64(len(output.Data)) / float64(in.Count)
	durationMs := int(time.Since(started).Milliseconds())
	imageSize := ResolveImageBillingSize(in.Size, outputSizes)
	log := &UsageLog{Model: in.Model, MediaType: optionalTrimmedStringPtr("image"), ImageCount: len(output.Data),
		ImageSize: &imageSize.BillingSize, ImageSizeSource: &imageSize.Source, ImageSizeBreakdown: imageSize.Breakdown,
		ImageInputSize: optionalTrimmedStringPtr(imageSize.InputSize), ImageOutputSize: optionalTrimmedStringPtr(imageSize.OutputSize),
		DurationMs: &durationMs, InboundEndpoint: optionalTrimmedStringPtr(c.FullPath()),
		UpstreamEndpoint: optionalTrimmedStringPtr(nanoGPTImagesPath)}
	if err := s.settleNanoGPTMedia(ctx, key, account, quota, hold, upstreamID, log, price); err != nil {
		return nil, err
	}
	output.Created = time.Now().Unix()
	return output, nil
}

func (s *OpenAIGatewayService) quoteNanoGPTMedia(ctx context.Context, key *APIKey, in NanoGPTMediaRequest, upstreamModel string, video bool) (*CostBreakdown, error) {
	model := in.Model
	resolved := s.resolveOpenAIChannelPricing(ctx, model, key)
	if !hasExplicitChannelOrGroupRate(resolved) {
		model = upstreamModel
		resolved = s.resolveOpenAIChannelPricing(ctx, model, key)
	}
	if !hasExplicitChannelOrGroupRate(resolved) || (resolved.Mode != BillingModePerRequest &&
		!(video && resolved.Mode == BillingModeVideo) && !(!video && resolved.Mode == BillingModeImage)) {
		return nil, ErrNanoGPTMediaPricing
	}
	baseRate := s.ResolveUserGroupRateMultiplier(ctx, key.UserID, *key.GroupID, key.Group.RateMultiplier)
	_, rate := computePeakAwareMultipliers(key, baseRate, time.Now())
	var units float64
	sizeTier := in.Size
	if video {
		rate = resolveVideoRateMultiplier(key, baseRate)
		if resolved.Mode == BillingModeVideo {
			units = float64(in.Seconds)
		}
	} else {
		sizeTier = NormalizeImageBillingTierOrDefault(sizeTier)
	}
	quote, err := s.billingService.CalculateCostUnified(CostInput{Ctx: ctx, Model: model, GroupID: key.GroupID, Group: key.Group,
		RateMultiplier: rate, Resolved: resolved, Resolver: s.resolver, RequestCount: in.Count, UsageUnits: units, SizeTier: sizeTier})
	if err != nil || quote == nil || !validCost(quote.ActualCost) || QuantizeUsageBillingAmount(quote.ActualCost) <= 0 {
		return nil, ErrNanoGPTMediaPricing
	}
	if limit := s.cfg.Billing.InflightReservation.MaxReservationUSD; limit > 0 && quote.ActualCost > limit {
		return nil, ErrNanoGPTMediaPricing
	}
	return quote, nil
}

func (s *OpenAIGatewayService) settleNanoGPTMedia(ctx context.Context, key *APIKey, account *Account, quota APIKeyQuotaUpdater, hold PrepaidUsageReservation,
	providerID string, log *UsageLog, price *CostBreakdown,
) error {
	ctx, cancel := detachedBillingContext(ctx)
	defer cancel()
	request := &prepaidChat{key: hold.Key, upstreamRequestID: providerID}
	ctx = context.WithValue(ctx, prepaidChatContextKey{}, request)
	log.UserID, log.APIKeyID, log.AccountID, log.GroupID = key.UserID, key.ID, account.ID, key.GroupID
	log.RequestedModel, log.UpstreamModel, log.UpstreamRequestID = log.Model, optionalTrimmedStringPtr(hold.Model), optionalTrimmedStringPtr(providerID)
	log.ActualCost, log.TotalCost, log.CreatedAt = price.ActualCost, price.TotalCost, time.Now()
	log.RequestType = RequestTypeSync
	log.BillingMode = optionalTrimmedStringPtr(price.BillingMode)
	if price.TotalCost > 0 {
		log.RateMultiplier = price.ActualCost / price.TotalCost
	}
	applied, err := applyUsageBilling(ctx, hold.Key.RequestID, log, &postUsageBillingParams{Cost: price, User: key.User,
		APIKey: key, Account: account, APIKeyService: quota, Platform: PlatformNanoGPT,
		AccountRateMultiplier: account.BillingRateMultiplier()}, s.billingDeps(), s.usageBillingRepo)
	if err != nil || !request.committed {
		return ErrPrepaidUsageUnavailable.WithCause(err)
	}
	if applied {
		writeUsageLogBestEffort(ctx, s.usageLogRepo, log, "service.nanogpt_media")
	}
	return nil
}

func (s *OpenAIGatewayService) setNanoGPTMediaTrace(c *gin.Context, hold PrepaidUsageReservation) {
	for name, value := range map[string]string{GatewayTraceHeader: hold.GatewayTraceID, BillingRequestHeader: hold.Key.RequestID} {
		c.Set(name, value)
		c.Header(name, value)
	}
}

func (s *OpenAIGatewayService) newNanoGPTMediaRequest(ctx context.Context, account *Account, method, path string,
	query url.Values, body []byte,
) (*http.Request, error) {
	base, err := s.validateUpstreamBaseURL(account.GetOpenAIBaseURL())
	if err != nil {
		return nil, err
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil, err
	}
	// The media endpoints use the same account host with protocol-specific paths.
	prefix := strings.TrimSuffix(baseURL.Path, "/")
	if stem, ok := strings.CutSuffix(prefix, "/api/v1"); ok {
		prefix = stem
	} else {
		prefix = strings.TrimSuffix(prefix, "/v1")
	}
	baseURL.Path = prefix + path
	baseURL.RawPath, baseURL.RawQuery, baseURL.Fragment = "", query.Encode(), ""
	req, err := http.NewRequestWithContext(WithHTTPUpstreamRedirectsDisabled(ctx), method, baseURL.String(), bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	key := account.GetOpenAIProtocolAPIKey()
	if key == "" {
		return nil, ErrPrepaidUsageUnavailable
	}
	if method == http.MethodPost {
		req.Header.Set("Authorization", "Bearer "+key)
		req.Header.Set("Content-Type", "application/json")
		req.GetBody = nil
	} else {
		req.Header.Set("X-API-Key", key)
	}
	req.Header.Set("Accept", "application/json")
	return req, nil
}

func (s *OpenAIGatewayService) doNanoGPTMedia(req *http.Request, account *Account) (*http.Response, error) {
	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	return s.httpUpstream.Do(req, proxy, account.ID, account.Concurrency)
}

func (s *OpenAIGatewayService) readNanoGPTMedia(c *gin.Context, req *http.Request, account *Account, path string) ([]byte, string, error) {
	SetActualOpenAIUpstreamEndpoint(c, path)
	resp, err := s.doNanoGPTMedia(req, account)
	if err != nil {
		return nil, "", ErrPrepaidUsageUnavailable.WithCause(err)
	}
	defer resp.Body.Close()
	id := NormalizeProviderTraceID(resp.Header.Get("X-Request-ID"))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, id, ErrPrepaidUsageUnavailable.WithCause(fmt.Errorf("NanoGPT media status %d", resp.StatusCode))
	}
	body, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, nil)
	return body, id, err
}
