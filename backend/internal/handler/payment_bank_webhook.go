package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/payment/provider"
	"github.com/gin-gonic/gin"
)

// BankWebhook receives the signed Timo transfer notifications from the Worker.
func (h *PaymentWebhookHandler) BankWebhook(c *gin.Context) {
	webhook, err := provider.BankWebhookFromEnv()
	if err != nil || h.paymentService == nil {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	const maxBankBody = 16 * 1024
	raw, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxBankBody))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			c.Status(http.StatusRequestEntityTooLarge)
		} else {
			c.Status(http.StatusBadRequest)
		}
		return
	}
	transfer, err := webhook.Verify(c.GetHeader("x-bank-timestamp"), c.GetHeader("x-bank-signature"), raw, time.Now())
	if err != nil {
		if errors.Is(err, provider.ErrBankWebhookAuthentication) {
			c.Status(http.StatusUnauthorized)
		} else {
			c.Status(http.StatusBadRequest)
		}
		return
	}
	if err := h.paymentService.ReceiveBankTransfer(c.Request.Context(), transfer, webhook.Prefix); err != nil {
		slog.Error("VietQR bank transfer could not be processed", "transaction", transfer.ID, "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusOK)
}
