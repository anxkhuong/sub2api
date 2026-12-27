package privatechat

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizeRequest(t *testing.T) {
	const valid = `{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"stream":false}`
	body, err := NormalizeRequest([]byte(valid), "chat-pro")
	require.NoError(t, err)
	require.JSONEq(t, valid, string(body))
	const streaming = `{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"stream":true,"stream_options":{"include_usage":true}}`
	body, err = NormalizeRequest([]byte(streaming), "chat-pro")
	require.NoError(t, err)
	require.JSONEq(t, streaming, string(body))

	for _, body := range []string{
		`{"model":"provider-4","messages":[{"role":"user","content":"hello"}]}`,
		`{"model":"chat-pro","model":"provider-4","messages":[{"role":"user","content":"hello"}]}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"stream":true,"stream_options":{"vendor_model":"vendor-4"}}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"stream_options":{"include_usage":true}}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"tools":[]}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"n":2}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":"hello"}],"max_tokens":1,"max_completion_tokens":100}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":null}]}`,
		`{"model":"chat-pro","messages":[{"role":"user","content":[{"type":"text","text":"hello"}]}]}`,
	} {
		_, err := NormalizeRequest([]byte(body), "chat-pro")
		require.Error(t, err, body)
	}
}

func TestProjectResponse(t *testing.T) {
	const upstream = `{
		"id":"provider-id","model":"vendor-4.2","object":"custom","created":123,"system_fingerprint":"vendor-fp",
		"choices":[{"index":19,"finish_reason":"stop","logprobs":{"backend":"vendor-4.2"},
		"message":{"role":"vendor-role","content":"Vendor-4.2 and vendor-4","reasoning_content":"secret-reasoning"}}],
		"usage":{"prompt_tokens":9,"completion_tokens":1,"provider_extension":"secret-usage"}
	}`
	body, err := ProjectResponse([]byte(upstream), "chat-pro", 9, 1, "vendor-4", "vendor-4.2")
	require.NoError(t, err)
	for _, secret := range []string{"vendor", "provider", "reasoning_content", "system_fingerprint", "logprobs", "custom"} {
		require.NotContains(t, string(body), secret)
	}
	var out map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &out))
	require.Len(t, out, 6)
	require.JSONEq(t, `"chat-pro"`, string(out["model"]))
	require.JSONEq(t, `[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"chat-pro and chat-pro"}}]`, string(out["choices"]))
	require.JSONEq(t, `{"prompt_tokens":9,"completion_tokens":1,"total_tokens":10}`, string(out["usage"]))
}

func TestRejectIncompatibleResponse(t *testing.T) {
	for _, body := range []string{
		`{"choices":[{"finish_reason":"vendor-error","message":{"content":"hello"}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"content":"hello","audio":{"id":"provider-id"}}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"content":"hello","tool_calls":[{}]}}]}`,
		`{"choices":[{"finish_reason":"stop","message":{"content":"hello"}}],"error":{"model":"internal-1"}}`,
		`data: {"id":"internal-1"}`,
	} {
		_, err := ProjectResponse([]byte(body), "chat-pro", 1, 1)
		require.Error(t, err, body)
	}
}
