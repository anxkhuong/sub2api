// Package privatechat defines the public wire format for private model aliases.
package privatechat

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ResponseReadyKey marks a response projected and settled by the gateway.
const ResponseReadyKey = "private-chat-response-ready"

// StreamReadyKey marks the first gateway-projected SSE write.
const StreamReadyKey = "private-chat-stream-ready"

// VideoReadyKey identifies an authenticated gateway video response.
const VideoReadyKey = "private-chat-video-ready"

// RouteKey asks routing middleware to keep the public model in the inbound body.
const RouteKey = "private-chat-route"

var (
	aliasPattern       = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	upstreamIdentifier = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:/-]{3,127}$`)
	identifierMarker   = regexp.MustCompile(`[0-9._:/-]`)
	errRequest         = errors.New("private chat accepts one text completion")
	errResponse        = errors.New("upstream response is not a text completion")
)

func ValidAlias(model string) bool { return aliasPattern.MatchString(model) }

// NormalizeRequest keeps the text-only surface independent of provider-specific options.
// Re-encoding removes duplicate fields before moderation, hashing, and forwarding.
func NormalizeRequest(body []byte, alias string) ([]byte, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(body, &fields) != nil {
		return nil, errRequest
	}
	for field, value := range fields {
		switch field {
		case "model", "messages", "stream", "n", "stream_options":
		case "max_tokens", "max_completion_tokens", "seed":
			var n *int
			if json.Unmarshal(value, &n) != nil || n == nil || (field != "seed" && *n <= 0) {
				return nil, errRequest
			}
		case "temperature", "top_p", "frequency_penalty", "presence_penalty":
			var number *float64
			if json.Unmarshal(value, &number) != nil || number == nil {
				return nil, errRequest
			}
		case "stop":
			var single *string
			if json.Unmarshal(value, &single) != nil || single == nil {
				var multiple []*string
				if json.Unmarshal(value, &multiple) != nil || len(multiple) == 0 {
					return nil, errRequest
				}
				for _, stop := range multiple {
					if stop == nil {
						return nil, errRequest
					}
				}
			}
		default:
			return nil, errRequest
		}
	}
	if fields["max_tokens"] != nil && fields["max_completion_tokens"] != nil {
		return nil, errRequest
	}
	var model *string
	if json.Unmarshal(fields["model"], &model) != nil || model == nil || *model != alias || !ValidAlias(alias) {
		return nil, errRequest
	}
	if stream, ok := fields["stream"]; ok && string(stream) != "false" && string(stream) != "true" {
		return nil, errRequest
	}
	if rawOptions, ok := fields["stream_options"]; ok {
		var options map[string]json.RawMessage
		if string(fields["stream"]) != "true" || json.Unmarshal(rawOptions, &options) != nil || options == nil {
			return nil, errRequest
		}
		for field, value := range options {
			if field != "include_usage" || (string(value) != "true" && string(value) != "false") {
				return nil, errRequest
			}
		}
		fields["stream_options"], _ = json.Marshal(options)
	}
	if n, ok := fields["n"]; ok && string(n) != "1" {
		return nil, errRequest
	}
	var messages []map[string]json.RawMessage
	if json.Unmarshal(fields["messages"], &messages) != nil || len(messages) == 0 {
		return nil, errRequest
	}
	for _, message := range messages {
		var role, content *string
		if len(message) != 2 || json.Unmarshal(message["role"], &role) != nil || role == nil ||
			json.Unmarshal(message["content"], &content) != nil || content == nil {
			return nil, errRequest
		}
		switch *role {
		case "system", "developer", "user", "assistant":
		default:
			return nil, errRequest
		}
	}
	fields["messages"], _ = json.Marshal(messages) // all RawMessages came from valid JSON
	return json.Marshal(fields)
}

type message struct {
	Role    string  `json:"role"`
	Content *string `json:"content"`
	Refusal *string `json:"refusal,omitempty"`
}

// ProjectResponse constructs a fresh payload. The provider can add arbitrary
// top-level or nested fields without changing what the client receives.
func ProjectResponse(body []byte, alias string, inputTokens, outputTokens int, upstreamModels ...string) ([]byte, error) {
	var response struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				message
				ToolCalls    []json.RawMessage `json:"tool_calls"`
				FunctionCall json.RawMessage   `json:"function_call"`
				Audio        json.RawMessage   `json:"audio"`
			} `json:"message"`
		} `json:"choices"`
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &response) != nil || len(response.Choices) != 1 || !isNull(response.Error) ||
		!ValidAlias(alias) || inputTokens < 0 || outputTokens < 0 || inputTokens+outputTokens < 0 {
		return nil, errResponse
	}
	choice := response.Choices[0]
	if (choice.Message.Content == nil && choice.Message.Refusal == nil) || len(choice.Message.ToolCalls) != 0 ||
		!isNull(choice.Message.FunctionCall) || !isNull(choice.Message.Audio) {
		return nil, errResponse
	}
	if !validFinishReason(choice.FinishReason) {
		return nil, errResponse
	}
	redact := modelNameRedactor(alias, upstreamModels)
	return json.Marshal(map[string]any{
		"id": "chatcmpl-" + uuid.NewString(), "object": "chat.completion", "created": time.Now().Unix(), "model": alias,
		"choices": []any{map[string]any{
			"index": 0, "finish_reason": choice.FinishReason,
			"message": message{Role: "assistant", Content: redact(choice.Message.Content), Refusal: redact(choice.Message.Refusal)},
		}},
		"usage": map[string]int{"prompt_tokens": inputTokens, "completion_tokens": outputTokens, "total_tokens": inputTokens + outputTokens},
	})
}

func isNull(value json.RawMessage) bool { return len(value) == 0 || string(value) == "null" }

func validFinishReason(reason string) bool {
	return reason == "stop" || reason == "length" || reason == "content_filter"
}

func redactableModel(alias, model string) bool {
	return !strings.EqualFold(alias, model) && upstreamIdentifier.MatchString(model) && identifierMarker.MatchString(model)
}

func modelIdentifierForms(name string) []string {
	if slash := strings.LastIndexByte(name, '/'); slash >= 0 {
		return []string{name, name[slash+1:]}
	}
	return []string{name}
}

func modelNameRedactor(alias string, models []string) func(*string) *string {
	var identifiers []string
	for _, model := range models {
		for _, name := range modelIdentifierForms(model) {
			if redactableModel(alias, name) {
				identifiers = append(identifiers, regexp.QuoteMeta(name))
			}
		}
	}
	if len(identifiers) == 0 {
		return func(s *string) *string { return s }
	}
	pattern := regexp.MustCompile(`(?i)` + strings.Join(identifiers, "|"))
	pattern.Longest()
	return func(s *string) *string {
		if s == nil {
			return nil
		}
		redacted := pattern.ReplaceAllLiteralString(*s, alias)
		return &redacted
	}
}
