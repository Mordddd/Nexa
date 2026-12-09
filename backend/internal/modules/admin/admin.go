package admin

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct{ DB *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) audit(c *gin.Context, action, entityType, entityID string, meta interface{}) {
	b, _ := json.Marshal(meta)
	_ = s.DB.Create(&models.AuditLog{
		ID: util.NewID(), ActorID: util.CtxUserID(c), Action: action,
		EntityType: entityType, EntityID: entityID, Metadata: string(b),
	}).Error
}

func (s *Service) ListUsers(c *gin.Context) {
	page, limit := util.ParsePage(c)
	q := s.DB.Model(&models.User{})
	if search := c.Query("search"); search != "" {
		q = q.Where("email LIKE ? OR name LIKE ?", "%"+search+"%", "%"+search+"%")
	}
	var total int64
	_ = q.Count(&total).Error
	var rows []models.User
	_ = q.Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	// Strip password hashes
	type pub struct {
		ID              string     `json:"id"`
		Name            string     `json:"name"`
		Email           string     `json:"email"`
		Role            string     `json:"role"`
		Status          string     `json:"status"`
		EmailVerifiedAt *time.Time `json:"email_verified_at"`
		CreatedAt       time.Time  `json:"created_at"`
	}
	var out []pub
	for _, u := range rows {
		out = append(out, pub{u.ID, u.Name, u.Email, u.Role, u.Status, u.EmailVerifiedAt, u.CreatedAt})
	}
	s.audit(c, "admin.list_users", "user", "", gin.H{"page": page})
	util.OKMeta(c, http.StatusOK, out, util.Page{Page: page, Limit: limit, Total: total})
}

func (s *Service) ListTransactions(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.Transaction{}).Count(&total).Error
	var rows []models.Transaction
	_ = s.DB.Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	s.audit(c, "admin.list_transactions", "transaction", "", nil)
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

func (s *Service) ListContainers(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.Container{}).Count(&total).Error
	var rows []models.Container
	_ = s.DB.Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	s.audit(c, "admin.list_containers", "container", "", nil)
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

func (s *Service) Analytics(c *gin.Context) {
	var totalUsers, activeUsers, totalTx, activeContainers int64
	_ = s.DB.Model(&models.User{}).Count(&totalUsers).Error
	_ = s.DB.Model(&models.User{}).Where("status = 'ACTIVE'").Count(&activeUsers).Error
	_ = s.DB.Model(&models.Transaction{}).Count(&totalTx).Error
	_ = s.DB.Model(&models.Container{}).Where("status = 'Running'").Count(&activeContainers).Error
	var revenue int64
	_ = s.DB.Model(&models.Transaction{}).Where("status = 'COMPLETED' AND amount < 0").Select("COALESCE(SUM(-amount),0)").Scan(&revenue).Error
	var aiCost int64
	_ = s.DB.Model(&models.AIUsage{}).Select("COALESCE(SUM(cost),0)").Scan(&aiCost).Error
	var aiTokens int64
	_ = s.DB.Model(&models.AIUsage{}).Select("COALESCE(SUM(input_tokens + output_tokens),0)").Scan(&aiTokens).Error
	// Provider health is honest: mock/simulated unless real provider configured.
	util.OK(c, http.StatusOK, gin.H{
		"total_users": totalUsers, "active_users": activeUsers,
		"total_transactions": totalTx, "total_revenue_idr": revenue,
		"active_containers": activeContainers,
		"ai_total_cost_idr": aiCost, "ai_total_tokens": aiTokens,
		"provider_health": gin.H{"ai": "mock_or_configured", "containers": "simulated_or_docker", "payments": "mock_or_sumopod_sandbox"},
	})
}

func (s *Service) SuspendUser(c *gin.Context) {
	var u models.User
	if err := s.DB.Where("id = ?", c.Param("id")).First(&u).Error; err != nil {
		util.ErrNotFound(c, "user not found")
		return
	}
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || (body.Status != "ACTIVE" && body.Status != "SUSPENDED") {
		util.ErrValidation(c, "status must be ACTIVE or SUSPENDED")
		return
	}
	_ = s.DB.Model(&u).Update("status", body.Status).Error
	s.audit(c, "admin.suspend_user", "user", u.ID, gin.H{"status": body.Status})
	util.OK(c, http.StatusOK, gin.H{"id": u.ID, "email": u.Email, "status": body.Status})
}
