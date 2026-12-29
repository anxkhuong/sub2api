package admin

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
)

func (h *PaymentHandler) ListBankTransfers(c *gin.Context) {
	page, size := response.ParsePagination(c)
	items, total, err := h.paymentService.ListBankTransferReviews(c.Request.Context(), page, size)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Paginated(c, items, total, page, size)
}

func (h *PaymentHandler) ReviewBankTransfer(c *gin.Context) {
	if !h.requirePaymentStepUp(c) {
		return
	}
	subject, _ := middleware.GetAuthSubjectFromContext(c)
	var request struct {
		OrderCode string `json:"order_code"`
		Dismiss   bool   `json:"dismiss"`
		Note      string `json:"note"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "invalid bank transfer review")
		return
	}
	err := h.paymentService.ReviewBankTransfer(c.Request.Context(), c.Param("id"), strings.ToUpper(strings.TrimSpace(request.OrderCode)),
		request.Dismiss, subject.UserID, request.Note)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{})
}
