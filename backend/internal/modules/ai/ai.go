package ai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/modules/wallet"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"

	aiprov "github.com/nexora/backend/internal/ai"
)

type Service struct {
	DB       *gorm.DB
	Cfg      *config.Config
	Wallet   *wallet.Service
	Provider aiprov.Provider
}

func New(db *gorm.DB, cfg *config.Config, w *wallet.Service) *Service {
	var prov aiprov.Provider
	if cfg.UseOpenAI() {
		prov = aiprov.NewOpenAI(cfg.OpenAIBaseURL, cfg.OpenAIAPIKey)
	} else {
		prov = aiprov.MockProvider{}
	}
	return &Service{DB: db, Cfg: cfg, Wallet: w, Provider: prov}
}

type pricing struct {
	InputPer1kIDR  int64 `json:"input_per_1k_idr"`
	OutputPer1kIDR int64 `json:"output_per_1k_idr"`
	PerRequestIDR  int64 `json:"per_request_idr"`
}

func parsePricing(s string) pricing {
	var p pricing
	_ = json.Unmarshal([]byte(s), &p)
	return p
}
func costFor(p pricing, in, out int) int64 {
	c := int64(in)*p.InputPer1kIDR/1000 + int64(out)*p.OutputPer1kIDR/1000 + p.PerRequestIDR
	if c < 0 {
		c = 0
	}
	return c
}

// GET /ai/models
func (s *Service) ListModels(c *gin.Context) {
	var rows []models.AIModel
	_ = s.DB.Where("enabled = ?", true).Order("category ASC, name ASC").Find(&rows).Error
	// Annotate provider status honestly: openai models are only usable when configured.
	type out struct {
		models.AIModel
		Provider  string `json:"provider"`
		Available bool   `json:"available"`
	}
	var res []out
	for _, m := range rows {
		var prov models.AIProvider
		_ = s.DB.Where("id = ?", m.ProviderID).First(&prov).Error
		avail := true
		if prov.ProviderType == "openai_compatible" && !s.Cfg.UseOpenAI() {
			avail = false
		}
		res = append(res, out{AIModel: m, Provider: prov.Name, Available: avail})
	}
	util.OK(c, http.StatusOK, res)
}

type chatReq struct {
	ModelID        string           `json:"model_id" binding:"required"`
	Messages       []aiprov.Message `json:"messages" binding:"required,min=1"`
	ConversationID string           `json:"conversation_id"`
}

// POST /ai/chat — reserve estimated cost, execute, reconcile actual, refund unused.
func (s *Service) Chat(c *gin.Context) {
	var req chatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var model models.AIModel
	if err := s.DB.Where("id = ? AND enabled = ?", req.ModelID, true).First(&model).Error; err != nil {
		// Also allow lookup by model_identifier
		if err := s.DB.Where("model_identifier = ? AND enabled = ?", req.ModelID, true).First(&model).Error; err != nil {
			util.ErrNotFound(c, "model not found or disabled")
			return
		}
	}
	var prov models.AIProvider
	_ = s.DB.Where("id = ?", model.ProviderID).First(&prov).Error
	if prov.ProviderType == "openai_compatible" && !s.Cfg.UseOpenAI() {
		util.Err(c, http.StatusBadGateway, "provider_not_configured", "this model requires OPENAI_API_KEY configuration; use a Nexora mock model instead")
		return
	}
	userID := util.CtxUserID(c)
	pr := parsePricing(model.PricingConfiguration)
	estIn := aiprov.EstimateTokens(req.Messages)
	estOut := 150 // reserve for ~150 output tokens
	estCost := costFor(pr, estIn, estOut)
	if estCost < 1 {
		estCost = 1
	}
	w, err := s.Wallet.GetWallet(userID)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	if w.Balance < estCost {
		util.Err(c, http.StatusPaymentRequired, "insufficient_balance",
			fmt.Sprintf("insufficient balance: need at least Rp%d for this request, balance Rp%d", estCost, w.Balance))
		return
	}
	// Reserve: debit estimated cost as a PENDING AI_USAGE ledger entry.
	reserveID := "ai-reserve-" + util.NewID()
	reserveTx, err := s.Wallet.CreatePending(userID, -estCost, "AI_USAGE", "AI usage reserve: "+model.Name, model.ID, reserveID)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	// Actually hold the funds: move balance down by estCost inside a tx.
	// We do this by debiting via a second step: update wallet directly here
	// (ledger row already exists as PENDING, so the hold is recorded).
	if err := s.DB.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance - ?", estCost)).Error; err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	// Execute provider (outside the DB transaction)
	content, inTok, outTok, err := s.Provider.Chat(c.Request.Context(), model.ModelIdentifier, req.Messages)
	if err != nil {
		// Refund full reserve
		_ = s.DB.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance + ?", estCost)).Error
		_ = s.DB.Model(reserveTx).Update("status", "FAILED").Error
		util.Err(c, http.StatusBadGateway, "ai_provider_error", err.Error())
		return
	}
	actual := costFor(pr, inTok, outTok)
	if actual < 1 && pr.PerRequestIDR == 0 {
		actual = 1
	}
	refund := estCost - actual
	if refund > 0 {
		_ = s.DB.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance + ?", refund)).Error
	}
	// Reconcile ledger + record usage
	_ = s.DB.Model(reserveTx).Updates(map[string]interface{}{"status": "COMPLETED", "amount": -actual}).Error
	_ = s.DB.Create(&models.AIUsage{
		ID: util.NewID(), UserID: userID, ModelID: model.ID,
		InputTokens: inTok, OutputTokens: outTok, Cost: actual, Status: "COMPLETED",
	}).Error
	// Conversation history
	convID := req.ConversationID
	if convID == "" {
		conv := &models.AIConversation{ID: util.NewID(), UserID: userID, ModelID: model.ID, Title: truncate(req.Messages[len(req.Messages)-1].Content, 80)}
		_ = s.DB.Create(conv).Error
		convID = conv.ID
	}
	for _, m := range req.Messages {
		_ = s.DB.Create(&models.AIMessage{ID: util.NewID(), ConversationID: convID, Role: m.Role, Content: m.Content}).Error
	}
	_ = s.DB.Create(&models.AIMessage{ID: util.NewID(), ConversationID: convID, Role: "assistant", Content: content}).Error
	_ = s.DB.Model(&models.AIConversation{}).Where("id = ?", convID).Update("updated_at", time.Now().UTC()).Error

	var fresh models.Wallet
	_ = s.DB.Where("id = ?", w.ID).First(&fresh).Error
	util.OK(c, http.StatusOK, gin.H{
		"conversation_id": convID, "model": model.ModelIdentifier, "model_id": model.ID,
		"provider": s.Provider.Name(), "content": content,
		"input_tokens": inTok, "output_tokens": outTok, "cost_idr": actual,
		"reserved_idr": estCost, "refunded_idr": refund, "wallet_balance": fresh.Balance,
	})
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// GET /ai/conversations
func (s *Service) ListConversations(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.AIConversation{}).Where("user_id = ?", util.CtxUserID(c)).Count(&total).Error
	var rows []models.AIConversation
	_ = s.DB.Where("user_id = ?", util.CtxUserID(c)).Order("updated_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

// GET /ai/usage
func (s *Service) ListUsage(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.AIUsage{}).Where("user_id = ?", util.CtxUserID(c)).Count(&total).Error
	var rows []models.AIUsage
	_ = s.DB.Where("user_id = ?", util.CtxUserID(c)).Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	var sumCost int64
	_ = s.DB.Model(&models.AIUsage{}).Where("user_id = ?", util.CtxUserID(c)).Select("COALESCE(SUM(cost),0)").Scan(&sumCost).Error
	util.OKMeta(c, http.StatusOK, gin.H{"usage": rows, "total_cost_idr": sumCost}, util.Page{Page: page, Limit: limit, Total: total})
}

// POST /ai/api-keys — full key shown ONLY at creation, only hash stored.
func (s *Service) CreateAPIKey(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
	}
	_ = c.ShouldBindJSON(&body)
	if body.Name == "" {
		body.Name = "default"
	}
	raw, _ := util.RandomToken(24)
	full := "nxk_" + raw
	hash := util.SHA256Hex(full)
	k := &models.AIAPIKey{ID: util.NewID(), UserID: util.CtxUserID(c), KeyHash: hash, KeyPrefix: full[:12], Name: body.Name}
	if err := s.DB.Create(k).Error; err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusCreated, gin.H{
		"id": k.ID, "name": k.Name, "key_prefix": k.KeyPrefix,
		"api_key": full, "message": "save this key now; it will not be shown again",
		"created_at": k.CreatedAt,
	})
}

func (s *Service) ListAPIKeys(c *gin.Context) {
	var rows []models.AIAPIKey
	_ = s.DB.Where("user_id = ? AND revoked_at IS NULL", util.CtxUserID(c)).Order("created_at DESC").Find(&rows).Error
	type out struct {
		ID        string    `json:"id"`
		Name      string    `json:"name"`
		KeyPrefix string    `json:"key_prefix"`
		CreatedAt time.Time `json:"created_at"`
	}
	var res []out
	for _, r := range rows {
		res = append(res, out{r.ID, r.Name, r.KeyPrefix, r.CreatedAt})
	}
	util.OK(c, http.StatusOK, res)
}

func (s *Service) DeleteAPIKey(c *gin.Context) {
	now := time.Now()
	res := s.DB.Model(&models.AIAPIKey{}).Where("id = ? AND user_id = ? AND revoked_at IS NULL", c.Param("id"), util.CtxUserID(c)).Update("revoked_at", now)
	if res.RowsAffected == 0 {
		util.ErrNotFound(c, "api key not found")
		return
	}
	util.OK(c, http.StatusOK, gin.H{"message": "api key revoked"})
}

var _ = strings.TrimSpace
