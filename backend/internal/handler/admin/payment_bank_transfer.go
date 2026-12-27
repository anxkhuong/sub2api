package admin

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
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
	var request struct {
		OrderCode string `json:"order_code"`
		Dismiss   bool   `json:"dismiss"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "invalid bank transfer review")
		return
	}
	err := h.paymentService.ReviewBankTransfer(c.Request.Context(), c.Param("id"), strings.ToUpper(strings.TrimSpace(request.OrderCode)), request.Dismiss)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{})
}
