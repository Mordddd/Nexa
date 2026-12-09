package marketplace

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/modules/wallet"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct {
	DB     *gorm.DB
	Wallet *wallet.Service
}

func New(db *gorm.DB, w *wallet.Service) *Service { return &Service{DB: db, Wallet: w} }

func (s *Service) ListProducts(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.MarketplaceProduct{}).Where("enabled = ?", true).Count(&total).Error
	var rows []models.MarketplaceProduct
	_ = s.DB.Where("enabled = ?", true).Order("created_at ASC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

func (s *Service) GetProduct(c *gin.Context) {
	var p models.MarketplaceProduct
	if err := s.DB.Where("id = ?", c.Param("id")).First(&p).Error; err != nil {
		util.ErrNotFound(c, "product not found")
		return
	}
	util.OK(c, http.StatusOK, p)
}

// POST /marketplace/purchase {product_id}
func (s *Service) Purchase(c *gin.Context) {
	var body struct {
		ProductID string `json:"product_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var p models.MarketplaceProduct
	if err := s.DB.Where("id = ? AND enabled = ?", body.ProductID, true).First(&p).Error; err != nil {
		util.ErrNotFound(c, "product not found or disabled")
		return
	}
	userID := util.CtxUserID(c)
	if p.Price > 0 {
		if _, err := s.Wallet.DebitAtomic(userID, p.Price, "PURCHASE", "Purchase: "+p.Name, p.ID, "purchase-"+util.NewID()); err != nil {
			if err == wallet.ErrInsufficientBalance {
				util.Err(c, http.StatusPaymentRequired, "insufficient_balance", "insufficient wallet balance; top up first")
				return
			}
			util.ErrInternal(c, err.Error())
			return
		}
	}
	var sub *models.Subscription
	if p.ProductType == "subscription" || p.ProductType == "api_access" {
		exp := time.Now().Add(30 * 24 * time.Hour)
		sub = &models.Subscription{ID: util.NewID(), UserID: userID, ProductID: p.ID, Status: "ACTIVE", StartsAt: time.Now().UTC(), ExpiresAt: &exp}
		_ = s.DB.Create(sub).Error
	}
	if p.ProductType == "fixed_credit" {
		// Credit package: the price paid is converted to wallet credit of the
		// same amount (documented in README); the product itself is the pack.
		_, _ = s.Wallet.CreditAtomic(userID, p.Price, "TOPUP", "AI credit pack: "+p.Name, p.ID, "creditpack-"+util.NewID())
	}
	util.OK(c, http.StatusCreated, gin.H{"product": p, "subscription": sub, "message": "purchase completed"})
}

func (s *Service) ListSubscriptions(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.Subscription{}).Where("user_id = ?", util.CtxUserID(c)).Count(&total).Error
	var rows []models.Subscription
	_ = s.DB.Where("user_id = ?", util.CtxUserID(c)).Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

// Admin helpers
func (s *Service) AdminCreateProduct(c *gin.Context) {
	var body struct {
		Name          string          `json:"name" binding:"required"`
		Description   string          `json:"description"`
		ProductType   string          `json:"product_type" binding:"required"`
		Price         int64           `json:"price"`
		Configuration json.RawMessage `json:"configuration"`
		Enabled       *bool           `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	if body.Price < 0 {
		util.ErrValidation(c, "price must be >= 0")
		return
	}
	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	p := &models.MarketplaceProduct{ID: util.NewID(), Name: body.Name, Description: body.Description,
		ProductType: body.ProductType, Price: body.Price, Configuration: string(body.Configuration), Enabled: enabled}
	if err := s.DB.Create(p).Error; err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusCreated, p)
}

func (s *Service) AdminUpdateProduct(c *gin.Context) {
	var p models.MarketplaceProduct
	if err := s.DB.Where("id = ?", c.Param("id")).First(&p).Error; err != nil {
		util.ErrNotFound(c, "product not found")
		return
	}
	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	// Only allow known fields
	allowed := map[string]bool{"name": true, "description": true, "product_type": true, "price": true, "configuration": true, "enabled": true}
	updates := map[string]interface{}{}
	for k, v := range body {
		if allowed[k] {
			updates[k] = v
		}
	}
	if len(updates) == 0 {
		util.ErrValidation(c, "no updatable fields")
		return
	}
	if err := s.DB.Model(&p).Updates(updates).Error; err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	_ = s.DB.Where("id = ?", p.ID).First(&p).Error
	util.OK(c, http.StatusOK, p)
}
