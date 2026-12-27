package privatechat

import (
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Stream projects native Chat Completions events onto the public text protocol.
// The final reason and usage are held separately until Billing has committed.
type Stream struct {
	alias        string
	id           string
	created      int64
	models       []string
	content      string // possible model-name prefix split across vendor deltas
	refusal      string
	roleSent     bool
	finishReason string
}

type streamDelta struct {
	Role    string `json:"role,omitempty"`
	Content string `json:"content,omitempty"`
	Refusal string `json:"refusal,omitempty"`
}

type streamChoice struct {
	Index        int         `json:"index"`
	Delta        streamDelta `json:"delta"`
	FinishReason *string     `json:"finish_reason"`
}

type streamUsage struct {
	Input  int `json:"prompt_tokens"`
	Output int `json:"completion_tokens"`
	Total  int `json:"total_tokens"`
}

type streamChunk struct {
	ID      string         `json:"id"`
	Object  string         `json:"object"`
	Created int64          `json:"created"`
	Model   string         `json:"model"`
	Choices []streamChoice `json:"choices"`
	Usage   *streamUsage   `json:"usage,omitempty"`
}

func NewStream(alias string, upstreamModels ...string) *Stream {
	s := &Stream{alias: alias, id: "chatcmpl-" + uuid.NewString(), created: time.Now().Unix()}
	for _, model := range upstreamModels {
		s.observeModel(model)
	}
	return s
}

func (s *Stream) observeModel(model string) {
	for _, name := range modelIdentifierForms(strings.ToLower(model)) {
		if len(s.models) < 8 && redactableModel(s.alias, name) && !slices.Contains(s.models, name) {
			s.models = append(s.models, name)
		}
	}
}

func (s *Stream) Finished() bool { return s.finishReason != "" }

// Project ignores upstream framing and provider extensions. A role, empty
// chunk, or usage report is never the first client-visible byte.
func (s *Stream) Project(payload []byte) ([]byte, error) {
	var frame struct {
		Model   string `json:"model"`
		Choices []struct {
			Index int `json:"index"`
			Delta struct {
				Content      string            `json:"content"`
				Refusal      string            `json:"refusal"`
				ToolCalls    []json.RawMessage `json:"tool_calls"`
				FunctionCall json.RawMessage   `json:"function_call"`
				Audio        json.RawMessage   `json:"audio"`
			} `json:"delta"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(payload, &frame) != nil || frame.Choices == nil || len(frame.Choices) > 1 || !isNull(frame.Error) {
		return nil, errResponse
	}
	s.observeModel(frame.Model)
	if len(frame.Choices) == 0 {
		return nil, nil
	}
	choice := frame.Choices[0]
	if s.Finished() || choice.Index != 0 || len(choice.Delta.ToolCalls) != 0 ||
		!isNull(choice.Delta.FunctionCall) || !isNull(choice.Delta.Audio) {
		return nil, errResponse
	}
	if choice.FinishReason != "" {
		if !validFinishReason(choice.FinishReason) {
			return nil, errResponse
		}
		s.finishReason = choice.FinishReason
	}
	var content, refusal string
	content, s.content = s.redact(s.content+choice.Delta.Content, false)
	refusal, s.refusal = s.redact(s.refusal+choice.Delta.Refusal, false)
	return s.textChunk(content, refusal), nil
}

func (s *Stream) Finish() []byte {
	content, _ := s.redact(s.content, true)
	refusal, _ := s.redact(s.refusal, true)
	delta := streamDelta{Content: content, Refusal: refusal}
	if !s.roleSent {
		delta.Role = "assistant"
	}
	return s.chunk([]streamChoice{{Delta: delta, FinishReason: &s.finishReason}}, nil)
}

func (s *Stream) Usage(input, output int) []byte {
	return s.chunk([]streamChoice{}, &streamUsage{Input: input, Output: output, Total: input + output})
}

func (s *Stream) textChunk(content, refusal string) []byte {
	if content == "" && refusal == "" {
		return nil
	}
	delta := streamDelta{Content: content, Refusal: refusal}
	if !s.roleSent {
		delta.Role = "assistant"
		s.roleSent = true
	}
	return s.chunk([]streamChoice{{Delta: delta}}, nil)
}

func (s *Stream) chunk(choices []streamChoice, usage *streamUsage) []byte {
	data, _ := json.Marshal(streamChunk{ID: s.id, Object: "chat.completion.chunk", Created: s.created,
		Model: s.alias, Choices: choices, Usage: usage}) // only concrete JSON primitives
	return data
}

// redact releases complete text and holds a bounded suffix only if a later
// delta could complete a known model name. Match the longest identifier first.
func (s *Stream) redact(text string, final bool) (emitted, pending string) {
	var b strings.Builder
	start := 0
	for i := 0; i < len(text); {
		longest := 0
		for _, model := range s.models {
			if !strings.EqualFold(text[i:i+1], model[:1]) {
				continue
			}
			if i+len(model) > len(text) {
				if !final && strings.EqualFold(text[i:], model[:len(text)-i]) {
					b.WriteString(text[start:i])
					return b.String(), strings.Clone(text[i:])
				}
			} else if len(model) > longest && strings.EqualFold(text[i:i+len(model)], model) {
				longest = len(model)
			}
		}
		if longest == 0 {
			i++
			continue
		}
		b.WriteString(text[start:i])
		b.WriteString(s.alias)
		i += longest
		start = i
	}
	if start == 0 {
		return text, ""
	}
	b.WriteString(text[start:])
	return b.String(), ""
}
