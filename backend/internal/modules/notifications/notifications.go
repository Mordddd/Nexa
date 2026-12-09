package notifications

import (
	"time"

	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct{ DB *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) Create(userID, title, message, typ string) {
	_ = s.DB.Create(&models.Notification{
		ID: util.NewID(), UserID: userID, Title: title, Message: message, Type: typ, CreatedAt: time.Now().UTC(),
	}).Error
}
func (s *Service) CreateTx(tx *gorm.DB, userID, title, message, typ string) {
	_ = tx.Create(&models.Notification{
		ID: util.NewID(), UserID: userID, Title: title, Message: message, Type: typ, CreatedAt: time.Now().UTC(),
	}).Error
}
