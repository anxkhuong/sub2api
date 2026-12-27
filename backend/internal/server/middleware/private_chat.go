package middleware

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/privatechat"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// NanoGPTMediaRoute identifies the only media entry points with durable billing
// and an allowlisted response. Dispatch must still enforce provider ownership.
func NanoGPTMediaRoute(method, fullPath string) bool {
	path := strings.TrimPrefix(fullPath, "/v1/")
	path = strings.TrimPrefix(path, "/")
	switch method {
	case http.MethodPost:
		return path == "images/generations" || path == "videos" || path == "videos/generations"
	case http.MethodGet:
		switch path {
		case "videos/:request_id", "videos/:request_id/content", "videos/generations/:request_id", "videos/generations/:request_id/content":
			return true
		}
	}
	return false
}

// PrivateChatGateway admits endpoints with a private success projection.
// Inner middleware can still inspect original failures.
func PrivateChatGateway() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.FullPath()
		chat := c.Request.Method == http.MethodPost && (path == "/v1/chat/completions" || path == "/chat/completions")
		if !chat && !NanoGPTMediaRoute(c.Request.Method, path) {
			c.Header("Cache-Control", "no-store")
			c.AbortWithStatusJSON(http.StatusForbidden, privateChatError(http.StatusForbidden))
			return
		}
		original := c.Writer
		c.Set(privatechat.RouteKey, true)
		w := &privateChatWriter{ResponseWriter: original, ctx: c, header: make(http.Header), status: http.StatusOK, size: -1}
		c.Writer = w
		defer func() { c.Writer = original }()
		c.Next()
		if !w.Written() && c.Request.Context().Err() == nil {
			if w.status == http.StatusOK {
				w.status = http.StatusBadGateway
			}
			w.WriteHeaderNow()
		}
	}
}

type privateChatWriter struct {
	gin.ResponseWriter
	ctx    *gin.Context
	header http.Header
	status int
	size   int
}

func (w *privateChatWriter) Header() http.Header { return w.header }
func (w *privateChatWriter) Status() int         { return w.status }
func (w *privateChatWriter) Size() int           { return w.size }
func (w *privateChatWriter) Written() bool       { return w.size >= 0 }

func (w *privateChatWriter) WriteHeader(status int) {
	if !w.Written() && status > 0 {
		w.status = status
	}
}

func (w *privateChatWriter) WriteHeaderNow() {
	if w.Written() {
		return
	}
	w.size = 0
	stream := w.ctx.GetBool(privatechat.StreamReadyKey)
	video := w.ctx.GetBool(privatechat.VideoReadyKey)
	if (w.status == http.StatusOK && !w.ctx.GetBool(privatechat.ResponseReadyKey) && !stream && !video) ||
		(!w.successful() && (w.status < 400 || w.status > 599)) {
		w.status = http.StatusBadGateway
	}
	status := w.status
	if !w.successful() && w.ctx.GetString(service.GatewayTraceHeader) != "" {
		// A hold was accepted. Use the same public failure for transport errors,
		// vendor rejections, incompatible responses, and settlement failures.
		status = http.StatusBadGateway
	}
	header := w.ResponseWriter.Header()
	header.Set("Content-Type", "application/json")
	header.Set("Cache-Control", "no-store")
	if stream && status == http.StatusOK {
		header.Set("Content-Type", "text/event-stream")
		header.Set("X-Accel-Buffering", "no")
	}
	if video && w.successful() {
		for _, name := range []string{"Content-Type", "Content-Length", "Content-Range", "X-Content-Type-Options"} {
			if value := w.header.Get(name); value != "" {
				header.Set(name, value)
			}
		}
	}
	for _, name := range []string{service.GatewayTraceHeader, service.BillingRequestHeader} {
		if value := w.ctx.GetString(name); value != "" {
			header.Set(name, value)
		}
	}
	w.ResponseWriter.WriteHeader(status)
	if !w.successful() {
		payload := privateChatError(status)
		if status == http.StatusConflict && w.ctx.Request.Method == http.MethodGet && NanoGPTMediaRoute(http.MethodGet, w.ctx.FullPath()) {
			payload = gin.H{"error": gin.H{"type": "video_pending", "message": "Video is still processing."}}
		}
		_ = json.NewEncoder(w.ResponseWriter).Encode(payload)
	} else {
		w.ResponseWriter.WriteHeaderNow()
	}
}

func (w *privateChatWriter) successful() bool {
	return w.status == http.StatusOK || (w.status == http.StatusPartialContent && w.ctx.GetBool(privatechat.VideoReadyKey))
}

func (w *privateChatWriter) Write(p []byte) (int, error) {
	w.WriteHeaderNow()
	if !w.successful() {
		w.size += len(p)
		return len(p), nil
	}
	n, err := w.ResponseWriter.Write(p)
	w.size += n
	return n, err
}

func (w *privateChatWriter) WriteString(s string) (int, error) { return w.Write([]byte(s)) }
func (w *privateChatWriter) Flush() {
	if w.Written() && w.status == http.StatusOK && w.ctx.GetBool(privatechat.StreamReadyKey) {
		w.ResponseWriter.Flush()
	}
}
func (w *privateChatWriter) Pusher() http.Pusher { return nil }
func (w *privateChatWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return nil, nil, errors.New("private chat does not allow a protocol upgrade")
}

func privateChatError(status int) gin.H {
	typ, message := "service_error", "The service could not complete this request."
	switch status {
	case http.StatusBadRequest:
		typ, message = "invalid_request_error", "Invalid request. Use a published model alias and the fields supported by this endpoint."
	case http.StatusUnsupportedMediaType:
		typ, message = "invalid_request_error", "Use application/json."
	case http.StatusUnauthorized:
		typ, message = "authentication_error", "Authentication failed."
	case http.StatusPaymentRequired:
		typ, message = "billing_error", "The request could not be authorized for billing."
	case http.StatusForbidden:
		typ, message = "permission_error", "This operation is unavailable."
	case http.StatusNotFound:
		typ, message = "not_found_error", "The requested resource is unavailable."
	case http.StatusConflict:
		typ, message = "idempotency_error", "This Idempotency-Key has already been used."
	case http.StatusRequestEntityTooLarge:
		typ, message = "invalid_request_error", "The request is too large."
	case http.StatusTooManyRequests:
		typ, message = "rate_limit_error", "The service is temporarily rate limited."
	}
	return gin.H{"error": gin.H{"type": typ, "message": message}}
}
