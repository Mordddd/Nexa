package payments

import (
	"bytes"
	"crypto/hmac"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/modules/notifications"
	"github.com/nexora/backend/internal/modules/wallet"
	"github.com/nexora/backend/internal/payments"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct {
	DB       *gorm.DB
	Cfg      *config.Config
	Provider payments.PaymentProvider
	Wallet   *wallet.Service
	Notify   *notifications.Service
}

func New(db *gorm.DB, cfg *config.Config, w *wallet.Service, n *notifications.Service) *Service {
	return &Service{DB: db, Cfg: cfg, Provider: payments.New(cfg), Wallet: w, Notify: n}
}

// POST /wallet/topups {amount_idr} — creates PENDING top-up + payment session.
func (s *Service) CreateTopup(c *gin.Context) {
	var body struct {
		AmountIDR int64  `json:"amount_idr" binding:"required"`
		Method    string `json:"method"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	if body.AmountIDR < 10000 || body.AmountIDR > 10000000 {
		util.ErrValidation(c, "amount must be between Rp10.000 and Rp10.000.000")
		return
	}
	userID := util.CtxUserID(c)
	orderID := "INV-" + util.NewID()[:8]
	idem := "topup-" + orderID
	tr, err := s.Wallet.CreatePending(userID, body.AmountIDR, "TOPUP", fmt.Sprintf("Top-up Rp%d via %s", body.AmountIDR, s.Provider.Name()), orderID, idem)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	resp, err := s.Provider.CreatePayment(c.Request.Context(), payments.CreatePaymentRequest{
		OrderID: orderID, Amount: body.AmountIDR, Currency: "IDR", MethodCode: "QRIS",
	})
	if err != nil {
		_ = s.DB.Model(tr).Update("status", "FAILED").Error
		util.ErrInternal(c, "payment provider error: "+err.Error())
		return
	}
	exp := time.Now().Add(24 * time.Hour)
	_ = s.DB.Create(&models.PaymentSession{
		ID: util.NewID(), TransactionID: tr.ID, Provider: s.Provider.Name(),
		ProviderReference: resp.PaymentID, CheckoutURL: resp.PaymentLinkURL,
		PaymentCode: resp.PaymentCode, Status: resp.Status, ExpiresAt: &exp,
	}).Error
	util.OK(c, http.StatusCreated, gin.H{
		"transaction": tr, "provider": s.Provider.Name(),
		"checkout_url": resp.PaymentLinkURL, "payment_code": resp.PaymentCode,
		"payment_id": resp.PaymentID, "order_id": orderID,
		"fee_idr": util.QRISFee(body.AmountIDR), "net_amount_idr": resp.NetAmount,
	})
}

// POST /payments/create {transaction_id}
func (s *Service) CreatePayment(c *gin.Context) {
	var body struct {
		TransactionID string `json:"transaction_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var tr models.Transaction
	if err := s.DB.Where("id = ? AND user_id = ?", body.TransactionID, util.CtxUserID(c)).First(&tr).Error; err != nil {
		util.ErrNotFound(c, "transaction not found")
		return
	}
	if tr.Status != "PENDING" {
		util.Err(c, http.StatusConflict, "invalid_state", "transaction is not pending")
		return
	}
	orderID := tr.ReferenceID
	if orderID == "" {
		orderID = "INV-" + tr.ID[:8]
	}
	resp, err := s.Provider.CreatePayment(c.Request.Context(), payments.CreatePaymentRequest{
		OrderID: orderID, Amount: tr.Amount, Currency: "IDR", MethodCode: "QRIS",
	})
	if err != nil {
		util.ErrInternal(c, "payment provider error: "+err.Error())
		return
	}
	exp := time.Now().Add(24 * time.Hour)
	ps := models.PaymentSession{ID: util.NewID(), TransactionID: tr.ID, Provider: s.Provider.Name(),
		ProviderReference: resp.PaymentID, CheckoutURL: resp.PaymentLinkURL,
		PaymentCode: resp.PaymentCode, Status: resp.Status, ExpiresAt: &exp}
	_ = s.DB.Create(&ps).Error
	util.OK(c, http.StatusCreated, gin.H{"payment_session": ps, "transaction": tr})
}

// GET /payments/:id
func (s *Service) GetPayment(c *gin.Context) {
	var ps models.PaymentSession
	if err := s.DB.Where("id = ?", c.Param("id")).First(&ps).Error; err != nil {
		util.ErrNotFound(c, "payment session not found")
		return
	}
	var tr models.Transaction
	if err := s.DB.Where("id = ?", ps.TransactionID).First(&tr).Error; err != nil || tr.UserID != util.CtxUserID(c) {
		util.ErrNotFound(c, "payment session not found")
		return
	}
	util.OK(c, http.StatusOK, gin.H{"payment_session": ps, "transaction": tr})
}

// creditOnce credits a top-up transaction exactly once (idempotent).
// Caller must have already deduped the webhook event.
func (s *Service) creditOnce(tr *models.Transaction) error {
	if tr.Status == "COMPLETED" {
		return nil
	}
	_, err := s.Wallet.CreditAtomic(tr.UserID, tr.Amount, "TOPUP", tr.Description, tr.ReferenceID, tr.IdempotencyKey)
	if err != nil {
		return err
	}
	// CreditAtomic completed the pending row when the idempotency key matched;
	// ensure status is COMPLETED in all paths.
	_ = s.DB.Model(&models.Transaction{}).Where("id = ?", tr.ID).Update("status", "COMPLETED").Error
	s.Notify.Create(tr.UserID, "Top-up successful", fmt.Sprintf("Your top-up of Rp%d has been credited.", tr.Amount), "PAYMENT")
	return nil
}

func (s *Service) findTxByOrder(orderID string) (*models.Transaction, error) {
	var tr models.Transaction
	if err := s.DB.Where("reference_id = ?", orderID).First(&tr).Error; err != nil {
		return nil, err
	}
	return &tr, nil
}

// HandleWebhook is shared by Sumopod and mock webhooks.
func (s *Service) HandleWebhook(c *gin.Context, providerName string) {
	raw, _ := io.ReadAll(c.Request.Body)
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	// Verification
	if providerName == "sumopod" {
		secret := s.Cfg.SumopodWebhookSecret
		if secret == "" {
			secret = s.Cfg.SumopodWebhookToken
		}
		if secret == "" {
			// No secret configured: do not silently accept in production.
			if s.Cfg.IsProd() {
				util.ErrUnauthorized(c, "webhook secret not configured")
				return
			}
			// Dev: accept but log clearly.
		} else {
			// Try Sumopod provider verification (Svix or static token).
			sp := payments.NewSumopod(s.Cfg)
			ok, err := sp.VerifyWebhook(secret, c.Request.Header, raw)
			if err != nil || !ok {
				util.ErrUnauthorized(c, "webhook signature verification failed")
				return
			}
		}
	}
	var p payments.WebhookPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		util.ErrValidation(c, "invalid webhook payload")
		return
	}
	if p.OrderID == "" || p.EventID == "" {
		// Fallback: derive event id from payment id + type
		if p.PaymentID != "" {
			p.EventID = p.PaymentID + ":" + p.Type
		} else {
			util.ErrValidation(c, "webhook payload missing order_id/event_id")
			return
		}
	}
	// Dedup: same event_id must never be processed twice.
	var existing models.PaymentWebhookEvent
	if err := s.DB.Where("event_id = ?", p.EventID).First(&existing).Error; err == nil {
		// Already processed (or in progress) — acknowledge, do not re-credit.
		util.OK(c, http.StatusOK, gin.H{"message": "duplicate webhook ignored", "event_id": p.EventID})
		return
	}
	now := time.Now()
	_ = s.DB.Create(&models.PaymentWebhookEvent{
		ID: util.NewID(), Provider: providerName, EventID: p.EventID,
		Payload: string(raw), ProcessedAt: &now,
	}).Error

	tr, err := s.findTxByOrder(p.OrderID)
	if err != nil {
		// Unknown order: acknowledge (provider retries otherwise) but record.
		util.OK(c, http.StatusOK, gin.H{"message": "unknown order_id, event recorded", "event_id": p.EventID})
		return
	}
	typ := strings.ToLower(p.Type)
	status := strings.ToLower(p.Status)
	if typ == "payment.completed" || status == "completed" || status == "paid" || status == "success" {
		if err := s.creditOnce(tr); err != nil {
			util.ErrInternal(c, err.Error())
			return
		}
		_ = s.DB.Model(&models.PaymentSession{}).Where("transaction_id = ?", tr.ID).Update("status", "COMPLETED").Error
	} else if typ == "payment.failed" || typ == "payment.expired" || status == "failed" || status == "expired" {
		_ = s.DB.Model(&models.Transaction{}).Where("id = ? AND status = 'PENDING'", tr.ID).Update("status", "FAILED").Error
		_ = s.DB.Model(&models.PaymentSession{}).Where("transaction_id = ?", tr.ID).Update("status", "FAILED").Error
	}
	util.OK(c, http.StatusOK, gin.H{"message": "webhook processed", "event_id": p.EventID})
}

// POST /payments/mock/confirm — DEV ONLY. Never enabled in production.
func (s *Service) MockConfirm(c *gin.Context) {
	if s.Cfg.IsProd() {
		util.ErrForbidden(c, "mock confirm is disabled in production")
		return
	}
	if s.Provider.Name() != "mock" {
		util.Err(c, http.StatusConflict, "not_mock_provider", "mock confirm is only available when the mock provider is active (SUMOPOD_API_KEY empty)")
		return
	}
	var body struct {
		TransactionID string `json:"transaction_id"`
		OrderID       string `json:"order_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var tr *models.Transaction
	var err error
	if body.TransactionID != "" {
		var t models.Transaction
		if err := s.DB.Where("id = ?", body.TransactionID).First(&t).Error; err != nil {
			util.ErrNotFound(c, "transaction not found")
			return
		}
		tr = &t
	} else if body.OrderID != "" {
		tr, err = s.findTxByOrder(body.OrderID)
		if err != nil {
			util.ErrNotFound(c, "transaction not found")
			return
		}
	} else {
		util.ErrValidation(c, "transaction_id or order_id is required")
		return
	}
	if tr.UserID != util.CtxUserID(c) {
		util.ErrForbidden(c, "not your transaction")
		return
	}
	// Record a mock webhook event for dedup parity.
	eventID := "mock-confirm-" + tr.ID
	var existing models.PaymentWebhookEvent
	if err := s.DB.Where("event_id = ?", eventID).First(&existing).Error; err == nil {
		util.OK(c, http.StatusOK, gin.H{"message": "duplicate mock confirm ignored", "transaction": tr})
		return
	}
	now := time.Now()
	_ = s.DB.Create(&models.PaymentWebhookEvent{ID: util.NewID(), Provider: "mock", EventID: eventID, Payload: `{"type":"payment.completed"}`, ProcessedAt: &now}).Error
	if err := s.creditOnce(tr); err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	_ = s.DB.Model(&models.PaymentSession{}).Where("transaction_id = ?", tr.ID).Update("status", "COMPLETED").Error
	// Return fresh transaction
	var fresh models.Transaction
	_ = s.DB.Where("id = ?", tr.ID).First(&fresh).Error
	util.OK(c, http.StatusOK, gin.H{"message": "mock payment confirmed (DEV ONLY)", "transaction": fresh})
}

var _ = hmac.New
