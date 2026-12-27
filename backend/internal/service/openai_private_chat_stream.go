package service

import (
	"context"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/privatechat"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

var errPrivateChatStream = errors.New("upstream did not return a complete private chat stream")

const privateChatStreamError = `{"error":{"type":"service_error","message":"The service could not complete this request."}}`

func (s *OpenAIGatewayService) streamPrivateChat(c *gin.Context, resp *http.Response, account *Account,
	prepaid *prepaidChat, result *OpenAIForwardResult, serviceTier *string, startTime time.Time,
) (*OpenAIForwardResult, error) {
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if resp.StatusCode != http.StatusOK || mediaType != "text/event-stream" {
		return nil, newOpenAIRawStreamTruncatedFailoverError(c, account, result.RequestID, errPrivateChatStream)
	}
	projection := privatechat.NewStream(prepaid.publicModelAlias, result.UpstreamModel, result.BillingModel)
	observer := upstreamResponseModelObserverFromContext(c)
	interval := anthropicNativeStreamInterval(s.cfg)
	pump := newAnthropicNativeLinePump(s.newUpstreamSSEScanner(resp.Body), interval, s.cfg)
	defer pump.stop()

	var usageReported, sentContent, done, nonretryable bool
	writeChunk := func(chunk string) error {
		if !sentContent {
			if prepaid.firstOutputTimer != nil {
				prepaid.firstOutputTimer.Stop()
			}
			if err := context.Cause(prepaid.streamCtx); err != nil {
				return err
			}
			ms := int(time.Since(startTime).Milliseconds())
			result.FirstTokenMs = &ms
			c.Set(privatechat.StreamReadyKey, true)
			sentContent = true // The write may commit even when it returns an error.
		}
		_, err := c.Writer.WriteString("data: " + chunk + "\n\n")
		if err == nil {
			c.Writer.Flush()
		}
		return err
	}

	consumeFrame := func(event, data string) error {
		if event == "error" || gjson.Get(data, "type").String() == "error" ||
			gjson.Get(data, "error").Type == gjson.JSON || gjson.Get(data, "error").Type == gjson.String {
			payload := []byte(data)
			message := extractUpstreamErrorMessage(payload)
			// Use the existing provider error policy for explicit in-band failures.
			nonretryable = !openAIStreamFailedEventShouldFailover(payload, message)
			MarkOpenAIUpstreamSafetyEvent(c, http.StatusOK, payload, result.RequestID)
			return errPrivateChatStream
		}
		if data == "" {
			return nil
		}
		if data == "[DONE]" {
			if !projection.Finished() || !usageReported {
				return errPrivateChatStream
			}
			done = true
			return nil
		}
		chunk, err := projection.Project([]byte(data))
		if err != nil {
			return err
		}
		if observer != nil {
			observer.ObserveOpenAI([]byte(data), "")
		}
		if projection.Finished() {
			if usage, ok := privateChatTerminalUsage(gjson.Get(data, "usage")); ok {
				result.Usage, usageReported = usage, true // repeated reports are snapshots
			}
		}
		if len(chunk) > 0 {
			return writeChunk(string(chunk))
		}
		return nil
	}

	var parser openAICompatSSEFrameParser
	var streamErr error
	for !done && streamErr == nil {
		line, err := pump.nextOrClientGone(prepaid.streamCtx.Done())
		if err != nil {
			streamErr = err
			if errors.Is(err, io.EOF) {
				streamErr = errPrivateChatStream
			}
			break
		}
		if err := context.Cause(prepaid.streamCtx); err != nil {
			streamErr = err
			break
		}
		if frame, ok := parser.AddLine(line); ok {
			streamErr = consumeFrame(frame.EventType, strings.TrimSpace(frame.Data))
		}
	}
	// Stop reading as soon as the terminal event or a failure is observed.
	_ = resp.Body.Close()
	if cause := context.Cause(prepaid.streamCtx); errors.Is(cause, context.DeadlineExceeded) && streamErr != nil {
		streamErr = cause
	}
	result.UpstreamResponseModel = observedUpstreamResponseModel(c)
	result.UpstreamResponseModelConflict = observedUpstreamResponseModelConflict(c)
	result.UpstreamResponseServiceTier = observedUpstreamResponseServiceTier(c)
	result.ServiceTier = resolvedOpenAIUpstreamServiceTier(c, serviceTier)
	result.Duration = time.Since(startTime)

	if streamErr != nil && !sentContent {
		if !nonretryable && c.Request.Context().Err() == nil {
			return nil, newOpenAIRawStreamTruncatedFailoverError(c, account, result.RequestID, streamErr)
		}
		return nil, ErrPrepaidUsageUnavailable.WithCause(streamErr)
	}
	if usageReported && (done || sentContent) {
		if prepaid.firstOutputTimer != nil {
			prepaid.firstOutputTimer.Stop()
		}
		if err := s.settlePrepaidChat(c.Request.Context(), prepaid, account, result); err != nil {
			streamErr = err
		}
	}
	if streamErr != nil {
		recordOpenAIRawStreamTruncation(c, account, result.RequestID, streamErr, "http_error")
		if sentContent && c.Request.Context().Err() == nil {
			_ = writeChunk(privateChatStreamError)
		}
		return nil, ErrPrepaidUsageUnavailable.WithCause(streamErr)
	}
	if err := writeChunk(string(projection.Finish())); err != nil {
		return nil, err
	}
	if prepaid.streamIncludeUsage {
		if err := writeChunk(string(projection.Usage(result.Usage.InputTokens, result.Usage.OutputTokens))); err != nil {
			return nil, err
		}
	}
	if err := writeChunk("[DONE]"); err != nil {
		return nil, err
	}
	return result, nil
}

func privateChatTerminalUsage(raw gjson.Result) (OpenAIUsage, bool) {
	if !raw.IsObject() {
		return OpenAIUsage{}, false
	}
	for _, names := range [][2]string{{"input_tokens", "prompt_tokens"}, {"output_tokens", "completion_tokens"}} {
		value := raw.Get(names[0])
		if !value.Exists() {
			value = raw.Get(names[1])
		}
		count, err := strconv.ParseInt(value.Raw, 10, 32)
		if value.Type != gjson.Number || err != nil || count < 0 {
			return OpenAIUsage{}, false
		}
	}
	usage, ok := openAIUsageFromGJSON(raw)
	return usage, ok && usage.InputTokens >= 0 && usage.OutputTokens >= 0 && usage.InputTokens+usage.OutputTokens > 0
}
