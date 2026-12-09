package notifications

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
)

// GET /notifications
func (s *Service) List(c *gin.Context) {
	page, limit := util.ParsePage(c)
	var total int64
	_ = s.DB.Model(&models.Notification{}).Where("user_id = ?", util.CtxUserID(c)).Count(&total).Error
	var rows []models.Notification
	_ = s.DB.Where("user_id = ?", util.CtxUserID(c)).Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	util.OKMeta(c, http.StatusOK, rows, util.Page{Page: page, Limit: limit, Total: total})
}

// POST /notifications/:id/read
func (s *Service) MarkRead(c *gin.Context) {
	now := time.Now()
	res := s.DB.Model(&models.Notification{}).Where("id = ? AND user_id = ?", c.Param("id"), util.CtxUserID(c)).Update("read_at", now)
	if res.RowsAffected == 0 {
		util.ErrNotFound(c, "notification not found")
		return
	}
	util.OK(c, http.StatusOK, gin.H{"message": "marked as read"})
}
