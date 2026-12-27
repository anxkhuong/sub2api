package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/privatechat"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestPrivateChatGateway(t *testing.T) {
	const trace = "a2322f2f-af96-4fe7-8077-0d9eb37b092e"
	for _, tt := range []struct {
		name, method, path string
		status, wantStatus int
		accepted, ready    bool
	}{
		{"projected success", "POST", "/v1/chat/completions", 200, 200, true, true},
		{"root alias", "POST", "/chat/completions", 200, 200, true, true},
		{"unprojected success", "POST", "/v1/chat/completions", 200, 502, false, false},
		{"upstream rejection", "POST", "/v1/chat/completions", 400, 502, true, false},
		{"upstream rate limit", "POST", "/v1/chat/completions", 429, 502, true, false},
		{"upstream redirect", "POST", "/v1/chat/completions", 307, 502, true, false},
		{"local authentication failure", "POST", "/v1/chat/completions", 401, 401, false, false},
		{"catalog", "GET", "/v1/models", 200, 403, false, false},
		{"legacy usage", "GET", "/v1/usage", 200, 403, false, false},
		{"WebSocket", "GET", "/v1/responses", 200, 403, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			called := false
			router.Handle(tt.method, tt.path, PrivateChatGateway(), func(c *gin.Context) {
				called = true
				if tt.accepted {
					c.Set(service.GatewayTraceHeader, trace)
				}
				c.Header(service.GatewayTraceHeader, "vendor-trace")
				c.Header("Location", "https://vendor.example.test")
				c.Header("X-Provider-Model", "vendor-model")
				c.Header("Retry-After", "5000")
				if tt.ready {
					c.Set(privatechat.ResponseReadyKey, true)
					c.JSON(tt.status, gin.H{"model": "chat-pro"})
				} else {
					c.JSON(tt.status, gin.H{"error": "vendor-model"})
				}
			})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			require.Equal(t, tt.wantStatus, w.Code)
			require.Equal(t, tt.wantStatus != http.StatusForbidden, called)
			require.Empty(t, w.Header().Get("Location"))
			require.Empty(t, w.Header().Get("X-Provider-Model"))
			require.Empty(t, w.Header().Get("Retry-After"))
			if tt.accepted {
				require.Equal(t, trace, w.Header().Get(service.GatewayTraceHeader))
			} else {
				require.Empty(t, w.Header().Get(service.GatewayTraceHeader))
			}
			require.NotContains(t, w.Body.String(), "vendor")
			if tt.ready {
				require.JSONEq(t, `{"model":"chat-pro"}`, w.Body.String())
			}
			if tt.wantStatus == http.StatusBadGateway {
				require.JSONEq(t, `{"error":{"type":"service_error","message":"The service could not complete this request."}}`, w.Body.String())
			}
		})
	}
}
