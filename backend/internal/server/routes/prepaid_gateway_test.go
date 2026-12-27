package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDurablePrepaidRouteGuard(t *testing.T) {
	for _, tc := range []struct {
		path, method string
		enabled      bool
		want         int
	}{
		{"/v1/chat/completions", http.MethodPost, true, 204},
		{"/chat/completions", http.MethodPost, true, 204},
		{"/v1/usage", http.MethodGet, true, 204},
		{"/v1/responses", http.MethodPost, true, 403},
		{"/v1/responses", http.MethodGet, true, 403},
		{"/v1/images/generations", http.MethodPost, true, 204},
		{"/v1/images/edits", http.MethodPost, true, 403},
		{"/v1/videos", http.MethodPost, true, 204},
		{"/v1/videos/:request_id/content", http.MethodGet, true, 204},
		{"/v1beta/models/*action", http.MethodPost, true, 403},
		{"/v1/responses", http.MethodPost, false, 204},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			router := gin.New()
			router.Handle(tc.method, tc.path, durablePrepaidRouteGuard(tc.enabled), func(c *gin.Context) { c.Status(204) })
			w := httptest.NewRecorder()
			path := tc.path
			if path == "/v1beta/models/*action" {
				path = "/v1beta/models/model:generateContent"
			}
			if path == "/v1/videos/:request_id/content" {
				path = "/v1/videos/job/content"
			}
			router.ServeHTTP(w, httptest.NewRequest(tc.method, path, nil))
			require.Equal(t, tc.want, w.Code)
		})
	}
}
