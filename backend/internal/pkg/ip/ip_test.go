//go:build unit

package ip

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGetTrustedClientIPUsesGinClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	require.NoError(t, r.SetTrustedProxies(nil))

	r.GET("/t", func(c *gin.Context) {
		c.String(200, GetTrustedClientIP(c))
	})

	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/t", nil)
	req.RemoteAddr = "9.9.9.9:12345"
	req.Header.Set("X-Forwarded-For", "1.2.3.4")
	req.Header.Set("X-Real-IP", "1.2.3.4")
	req.Header.Set("CF-Connecting-IP", "1.2.3.4")
	r.ServeHTTP(w, req)

	require.Equal(t, 200, w.Code)
	require.Equal(t, "9.9.9.9", w.Body.String())
}

func TestCheckIPRestrictionWithCompiledRules(t *testing.T) {
	whitelist := CompileIPRules([]string{"10.0.0.0/8", "192.168.1.2"})
	blacklist := CompileIPRules([]string{"10.1.1.1"})

	allowed, reason := CheckIPRestrictionWithCompiledRules("10.2.3.4", whitelist, blacklist)
	require.True(t, allowed)
	require.Equal(t, "", reason)

	allowed, reason = CheckIPRestrictionWithCompiledRules("10.1.1.1", whitelist, blacklist)
	require.False(t, allowed)
	require.Equal(t, "access denied", reason)
}

func TestCheckIPRestrictionWithCompiledRules_InvalidWhitelistStillDenies(t *testing.T) {
	// 与旧实现保持一致：白名单有配置但全无效时，最终应拒绝访问。
	invalidWhitelist := CompileIPRules([]string{"not-a-valid-pattern"})
	allowed, reason := CheckIPRestrictionWithCompiledRules("8.8.8.8", invalidWhitelist, nil)
	require.False(t, allowed)
	require.Equal(t, "access denied", reason)
}

func TestResolveClientIPTrustedChain(t *testing.T) {
	proxies := CompileIPRules([]string{"10.0.0.0/24"})
	for _, tc := range []struct {
		name   string
		peer   string
		values []string
		want   string
	}{
		{"untrusted peer", "203.0.113.8:1234", []string{"192.0.2.11"}, "203.0.113.8"},
		{"nearest untrusted address", "10.0.0.2:1234", []string{"192.0.2.11", "198.51.100.17, 10.0.0.1"}, "198.51.100.17"},
		{"invalid trusted suffix", "10.0.0.2:1234", []string{"192.0.2.11, invalid"}, "10.0.0.2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest("GET", "/", nil)
			c.Request.RemoteAddr = tc.peer
			for _, value := range tc.values {
				c.Request.Header.Add("X-Forwarded-For", value)
			}
			addr := ResolveClientIP(c, proxies, []string{"X-Forwarded-For"})
			SetTrustedClientIP(c, addr)
			require.Equal(t, tc.want, GetClientIP(c))
			require.Equal(t, tc.want, GetTrustedClientIP(c))
		})
	}
}
