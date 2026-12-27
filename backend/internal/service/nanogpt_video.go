package service

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var nanoGPTVideoContentRange = regexp.MustCompile(`^bytes [0-9]+-[0-9]+/[0-9]+$`)

func (s *OpenAIGatewayService) ReplayNanoGPTVideo(ctx context.Context, c *gin.Context, key *APIKey, requestID, payloadHash string) (*NanoGPTVideoView, error) {
	repo, ok := s.usageBillingRepo.(NanoGPTVideoRepository)
	if !ok {
		return nil, ErrPrepaidUsageUnavailable
	}
	record, err := repo.LoadNanoGPTVideo(ctx, key.ID, key.UserID, "", requestID)
	if errors.Is(err, ErrNanoGPTVideoNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if record.Hold.Key.PayloadHash != payloadHash || record.Job.GroupID != key.Group.ID {
		return nil, ErrPrepaidRequestConflict
	}
	s.setNanoGPTMediaTrace(c, record.Hold)
	view := nanoGPTVideoView(record, "queued")
	switch record.State {
	case "released":
		view.Status = "failed"
	case "settled":
		view.Status, view.ContentURL = "completed", "/v1/videos/"+view.ID+"/content"
	}
	return &view, nil
}

// NanoGPTVideo reads the job through the exact API-key account that submitted
// it. A complete result is published only after the existing hold is settled.
func (s *OpenAIGatewayService) NanoGPTVideo(ctx context.Context, c *gin.Context, key *APIKey, quota APIKeyQuotaUpdater,
	publicID string, content bool,
) (NanoGPTVideoView, *http.Response, error) {
	trace, ok := strings.CutPrefix(publicID, NanoGPTVideoIDPrefix)
	if !ok || uuid.Validate(trace) != nil {
		return NanoGPTVideoView{}, nil, ErrNanoGPTVideoNotFound
	}
	repo, ok := s.usageBillingRepo.(NanoGPTVideoRepository)
	if !ok {
		return NanoGPTVideoView{}, nil, ErrPrepaidUsageUnavailable
	}
	record, err := repo.LoadNanoGPTVideo(ctx, key.ID, key.UserID, trace, "")
	if err != nil {
		return NanoGPTVideoView{}, nil, err
	}
	if record.Job.GroupID != key.Group.ID {
		return NanoGPTVideoView{}, nil, ErrNanoGPTVideoNotFound
	}
	view := nanoGPTVideoView(record, "in_progress")
	if record.State == "released" {
		view.Status = "failed"
		if content {
			return view, nil, ErrNanoGPTVideoNotFound
		}
		return view, nil, nil
	}
	account, err := s.accountRepo.GetByID(ctx, record.Hold.AccountID)
	if err != nil || !account.SupportsOpenAIEndpointCapability(OpenAIEndpointCapabilityNanoGPTMedia) || !account.IsActive() {
		return view, nil, ErrPrepaidUsageUnavailable.WithCause(err)
	}
	request, err := s.newNanoGPTMediaRequest(ctx, account, http.MethodGet, nanoGPTVideoStatusPath, url.Values{"requestId": {record.Job.RunID}}, nil)
	if err != nil {
		return view, nil, err
	}
	body, _, err := s.readNanoGPTMedia(c, request, account, nanoGPTVideoStatusPath)
	if err != nil {
		return view, nil, err
	}
	var result struct {
		RequestID string `json:"requestId"`
		Data      struct {
			Status string `json:"status"`
			Output struct {
				Video struct {
					URL string `json:"url"`
				} `json:"video"`
			} `json:"output"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &result) != nil || result.RequestID != record.Job.RunID {
		return view, nil, ErrPrepaidUsageUnavailable
	}
	switch result.Data.Status {
	case "QUEUED", "IN_QUEUE", "PENDING", "IN_PROGRESS", "PROCESSING":
		if content {
			return view, nil, ErrNanoGPTVideoPending
		}
		return view, nil, nil
	case "FAILED", "CANCELED", "CANCELLED", "TIMED_OUT":
		view.Status = "failed"
		if record.State == "held" {
			releaseCtx, cancel := detachedBillingContext(ctx)
			defer cancel()
			if err := repo.ReleaseNanoGPTVideoHold(releaseCtx, record.Hold); err != nil {
				return view, nil, err
			}
			s.invalidatePrepaidBalance(releaseCtx, key.UserID)
		}
		if content {
			return view, nil, ErrNanoGPTVideoNotFound
		}
		return view, nil, nil
	case "COMPLETED":
	default:
		return view, nil, ErrPrepaidUsageUnavailable
	}
	query, err := nanoGPTVideoContentQuery(request.URL, result.Data.Output.Video.URL)
	if err != nil {
		return view, nil, err
	}
	s.setNanoGPTMediaTrace(c, record.Hold)
	if record.State != "settled" {
		if record.State == PrepaidUsageReady {
			if err := s.CheckPrepaidChatRetry(ctx, record.Hold.Key, record.Hold.UserID); !errors.Is(err, ErrPrepaidRequestExists) {
				return view, nil, ErrPrepaidUsageUnavailable.WithCause(err)
			}
		} else {
			durationMs := int(time.Since(record.CreatedAt).Milliseconds())
			log := &UsageLog{Model: record.Job.PublicModel, MediaType: optionalTrimmedStringPtr("video"), VideoCount: 1, VideoResolution: optionalTrimmedStringPtr(record.Job.Resolution),
				VideoDurationSeconds: &record.Job.Seconds, DurationMs: &durationMs, InboundEndpoint: optionalTrimmedStringPtr("/v1/videos"),
				UpstreamEndpoint: optionalTrimmedStringPtr(nanoGPTVideoCreatePath)}
			price := &CostBreakdown{ActualCost: record.Hold.Amount, TotalCost: record.Job.BaseCost, BillingMode: string(BillingModeVideo)}
			if err := s.settleNanoGPTMedia(ctx, key, account, quota, record.Hold, record.Job.UpstreamRequestID, log, price); err != nil {
				return view, nil, err
			}
		}
	}
	view.Status, view.ContentURL = "completed", "/v1/videos/"+publicID+"/content"
	if !content {
		return view, nil, nil
	}
	return s.readNanoGPTVideoContent(ctx, c, account, view, query)
}

func (s *OpenAIGatewayService) readNanoGPTVideoContent(ctx context.Context, c *gin.Context, account *Account,
	view NanoGPTVideoView, query url.Values,
) (NanoGPTVideoView, *http.Response, error) {
	req, err := s.newNanoGPTMediaRequest(ctx, account, http.MethodGet, nanoGPTVideoContentPath, query, nil)
	if err != nil {
		return view, nil, err
	}
	req.Header.Set("Accept", "video/*")
	if rangeHeader := c.GetHeader("Range"); rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	SetActualOpenAIUpstreamEndpoint(c, nanoGPTVideoContentPath)
	resp, err := s.doNanoGPTMedia(req, account)
	if err != nil {
		return view, nil, ErrPrepaidUsageUnavailable.WithCause(err)
	}
	contentType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if (resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent) ||
		(resp.StatusCode == http.StatusPartialContent && !nanoGPTVideoContentRange.MatchString(resp.Header.Get("Content-Range"))) ||
		(contentType != "video/mp4" && contentType != "video/webm" && contentType != "video/quicktime") {
		resp.Body.Close()
		return view, nil, ErrPrepaidUsageUnavailable
	}
	resp.Header.Set("Content-Type", contentType)
	return view, resp, nil
}

func nanoGPTVideoView(record *NanoGPTVideoRecord, status string) NanoGPTVideoView {
	return NanoGPTVideoView{ID: NanoGPTVideoIDPrefix + record.Hold.GatewayTraceID, Model: record.Job.PublicModel, Status: status}
}

// Only relay NanoGPT's own hosted asset route. Rebuild it against the account
// base with the stored credential and never fetch an arbitrary provider URL.
func nanoGPTVideoContentQuery(statusURL *url.URL, raw string) (url.Values, error) {
	u, err := url.Parse(raw)
	if err != nil || raw == "" || u.User != nil || u.Fragment != "" || u.Opaque != "" ||
		u.Path != strings.TrimSuffix(statusURL.Path, nanoGPTVideoStatusPath)+nanoGPTVideoContentPath {
		return nil, ErrPrepaidUsageUnavailable
	}
	if u.Host != "" && (!strings.EqualFold(u.Host, statusURL.Host) || u.Scheme != statusURL.Scheme) {
		officialHost := func(u *url.URL) bool {
			return u.Scheme == "https" && (strings.EqualFold(u.Host, "api.nano-gpt.com") || strings.EqualFold(u.Host, "nano-gpt.com"))
		}
		if !officialHost(u) || !officialHost(statusURL) {
			return nil, ErrPrepaidUsageUnavailable
		}
	}
	query := u.Query()
	runID, model := query.Get("runId"), query.Get("model")
	if runID == "" || len(runID) > 128 || validateUpstreamPathSegment("video content job", runID) != nil ||
		model == "" || len(model) > 200 || (query.Get("variant") != "" && query.Get("variant") != "video") {
		return nil, ErrPrepaidUsageUnavailable
	}
	return url.Values{"runId": {runID}, "model": {model}, "variant": {"video"}}, nil
}
