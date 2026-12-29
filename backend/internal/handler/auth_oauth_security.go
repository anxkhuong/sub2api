package handler

import (
	"net/url"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	oauthBindingVerifiedKey = "oauth_binding_reauthenticated"
	oauthBindingProviderKey = "oauth_binding_provider"
	oauthBindingGrantKey    = "oauth_binding_account_version"
)

// StartVerifiedOAuthBinding is served behind the same JWT and session-binding
// middleware as the rest of the authenticated user API.
func (h *AuthHandler) StartVerifiedOAuthBinding(c *gin.Context) {
	subject, ok := middleware.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "Authentication required")
		return
	}
	var req struct {
		Provider string `json:"provider" binding:"required"`
		Password string `json:"password" binding:"max=72"`
		TotpCode string `json:"totp_code" binding:"omitempty,len=6,numeric"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Enter your current password or a six-digit authenticator code")
		return
	}
	user, err := h.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	if user.TotpEnabled {
		if h.totpService == nil {
			response.ErrorFrom(c, infraerrors.ServiceUnavailable("TOTP_UNAVAILABLE", "Authenticator verification is unavailable"))
			return
		}
		if err := h.totpService.VerifyCode(c.Request.Context(), user.ID, req.TotpCode); err != nil {
			response.ErrorFrom(c, err)
			return
		}
	} else if !user.CheckPassword(req.Password) {
		response.ErrorFrom(c, infraerrors.Forbidden("OAUTH_BIND_REAUTH_REQUIRED", "Confirm your current password before linking a sign-in method"))
		return
	}

	query := c.Request.URL.Query()
	query.Set("intent", oauthIntentBindCurrentUser)
	c.Request.URL.RawQuery = query.Encode()
	c.Set(oauthBindingVerifiedKey, true)
	c.Set(oauthBindingProviderKey, req.Provider)
	c.Set(oauthBindingGrantKey, strconv.FormatInt(user.TokenVersion, 10))
	switch req.Provider {
	case "linuxdo":
		h.LinuxDoOAuthStart(c)
	case "wechat":
		h.WeChatOAuthStart(c)
	case "oidc":
		h.OIDCOAuthStart(c)
	case "dingtalk":
		h.DingTalkOAuthStart(c)
	default:
		response.BadRequest(c, "Unsupported OAuth provider for account linking")
	}
}

func (h *AuthHandler) oauthLoginCompletion(c *gin.Context, user *service.User) (gin.H, error) {
	if err := ensureLoginUserActive(user); err != nil {
		return nil, err
	}
	if err := h.ensureBackendModeAllowsUser(c.Request.Context(), user); err != nil {
		return nil, err
	}
	if user.TotpEnabled {
		if h.totpService == nil {
			return nil, infraerrors.ServiceUnavailable("TOTP_UNAVAILABLE", "Authenticator verification is unavailable")
		}
		token, err := h.totpService.CreateLoginSession(c.Request.Context(), user.ID, user.Email)
		if err != nil {
			return nil, err
		}
		c.Header("Cache-Control", "no-store")
		return gin.H{"requires_2fa": true, "temp_token": token, "user_email_masked": service.MaskEmail(user.Email)}, nil
	}
	pair, err := h.authService.GenerateTokenPair(c.Request.Context(), user, "")
	if err != nil {
		return nil, err
	}
	h.authService.RecordSuccessfulLogin(c.Request.Context(), user.ID)
	return gin.H{"access_token": pair.AccessToken, "refresh_token": pair.RefreshToken,
		"expires_in": pair.ExpiresIn, "token_type": "Bearer"}, nil
}

func (h *AuthHandler) respondOAuthLoginCompletion(c *gin.Context, user *service.User) {
	payload, err := h.oauthLoginCompletion(c, user)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	// Registration completion endpoints historically return raw JSON.
	c.JSON(200, payload)
}

func (h *AuthHandler) redirectOAuthLoginCompletion(c *gin.Context, user *service.User, frontendCallback, redirectTo string) {
	payload, err := h.oauthLoginCompletion(c, user)
	if err != nil {
		redirectOAuthError(c, frontendCallback, "login_failed", infraerrors.Reason(err), infraerrors.Message(err))
		return
	}
	fragment := url.Values{}
	for k, value := range payload {
		switch v := value.(type) {
		case string:
			fragment.Set(k, v)
		case bool:
			fragment.Set(k, strconv.FormatBool(v))
		case int:
			fragment.Set(k, strconv.Itoa(v))
		case int64:
			fragment.Set(k, strconv.FormatInt(v, 10))
		}
	}
	fragment.Set("redirect", strings.TrimSpace(redirectTo))
	redirectWithFragment(c, frontendCallback, fragment)
}
