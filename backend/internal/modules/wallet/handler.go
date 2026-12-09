package wallet

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/util"
)

type Handler struct{ Svc *Service }

func NewHandler(s *Service) *Handler { return &Handler{Svc: s} }

// GET /wallet
func (h *Handler) GetWallet(c *gin.Context) {
	w, err := h.Svc.GetWallet(util.CtxUserID(c))
	if err != nil {
		util.ErrNotFound(c, "wallet not found")
		return
	}
	topups, spending := h.Svc.Totals(util.CtxUserID(c))
	util.OK(c, http.StatusOK, gin.H{
		"id": w.ID, "user_id": w.UserID, "currency": w.Currency, "balance": w.Balance,
		"total_topups": topups, "total_spending": spending,
		"created_at": w.CreatedAt, "updated_at": w.UpdatedAt,
	})
}

// GET /wallet/transactions
func (h *Handler) ListTransactions(c *gin.Context) {
	page, limit := util.ParsePage(c)
	rows, total, err := h.Svc.ListTransactions(util.CtxUserID(c), page, limit)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}
