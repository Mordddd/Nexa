package auth

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/mail"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Service struct {
	DB     *gorm.DB
	Cfg    *config.Config
	Mailer mail.ConsoleMailer
}

func New(db *gorm.DB, cfg *config.Config) *Service {
	return &Service{DB: db, Cfg: cfg}
}

type registerReq struct {
	Name            string `json:"name" binding:"required,min=2,max=255"`
	Email           string `json:"email" binding:"required,email"`
	Password        string `json:"password" binding:"required"`
	PasswordConfirm string `json:"password_confirmation" binding:"required"`
}

func (s *Service) issueTokens(c *gin.Context, u *models.User) (string, string, error) {
	access, err := util.SignAccess(s.Cfg.JWTSecret, u.ID, u.Email, u.Role, time.Duration(s.Cfg.JWTAccessTTLMin)*time.Minute)
	if err != nil {
		return "", "", err
	}
	raw, err := util.RandomToken(32)
	if err != nil {
		return "", "", err
	}
	rt := models.RefreshToken{
		ID: util.NewID(), UserID: u.ID, TokenHash: util.SHA256Hex(raw),
		ExpiresAt: time.Now().Add(time.Duration(s.Cfg.RefreshTTLDays) * 24 * time.Hour),
	}
	if err := s.DB.Create(&rt).Error; err != nil {
		return "", "", err
	}
	// HttpOnly cookie for browser sessions; API clients use the JSON body.
	c.SetCookie("refresh_token", raw, s.Cfg.RefreshTTLDays*24*3600, "/", "", s.Cfg.IsProd(), true)
	return access, raw, nil
}

func publicUser(u *models.User) gin.H {
	return gin.H{"id": u.ID, "name": u.Name, "email": u.Email, "role": u.Role,
		"email_verified_at": u.EmailVerifiedAt, "status": u.Status,
		"created_at": u.CreatedAt, "updated_at": u.UpdatedAt}
}

// Register creates user + wallet in one transaction, plus a verification token
// printed via the console mailer (dev only; never claim email delivery).
func (s *Service) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	if !util.ValidEmail(req.Email) {
		util.ErrValidation(c, "invalid email format")
		return
	}
	if msg := util.ValidPassword(req.Password); msg != "" {
		util.ErrValidation(c, msg)
		return
	}
	if req.Password != req.PasswordConfirm {
		util.ErrValidation(c, "password confirmation does not match")
		return
	}
	var existing models.User
	if err := s.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		util.Err(c, http.StatusConflict, "duplicate_email", "an account with this email already exists")
		return
	}
	hash, err := util.HashPassword(req.Password)
	if err != nil {
		util.ErrInternal(c, "failed to hash password")
		return
	}
	var user *models.User
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		u := &models.User{ID: util.NewID(), Name: req.Name, Email: req.Email, PasswordHash: hash, Role: "USER", Status: "ACTIVE"}
		if err := tx.Create(u).Error; err != nil {
			return err
		}
		if err := tx.Create(&models.Wallet{ID: util.NewID(), UserID: u.ID, Currency: "IDR", Balance: 0}).Error; err != nil {
			return err
		}
		user = u
		return nil
	})
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	// Email verification token (console mailer in dev)
	tok, _ := util.RandomToken(24)
	_ = s.DB.Create(&models.EmailVerificationToken{
		ID: util.NewID(), UserID: user.ID, TokenHash: util.SHA256Hex(tok),
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}).Error
	s.Mailer.SendVerification(user.Email, tok)
	access, refresh, err := s.issueTokens(c, user)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusCreated, gin.H{"user": publicUser(user), "access_token": access, "refresh_token": refresh})
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (s *Service) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var u models.User
	if err := s.DB.Where("email = ?", req.Email).First(&u).Error; err != nil {
		util.ErrUnauthorized(c, "invalid email or password")
		return
	}
	if u.Status == "SUSPENDED" {
		util.Err(c, http.StatusForbidden, "account_suspended", "account is suspended")
		return
	}
	if !util.CheckPassword(u.PasswordHash, req.Password) {
		util.ErrUnauthorized(c, "invalid email or password")
		return
	}
	access, refresh, err := s.issueTokens(c, &u)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusOK, gin.H{"user": publicUser(&u), "access_token": access, "refresh_token": refresh})
}

// Refresh rotates the refresh token: old token is revoked, a new one issued.
func (s *Service) Refresh(c *gin.Context) {
	raw := c.GetHeader("X-Refresh-Token")
	if raw == "" {
		if ck, err := c.Cookie("refresh_token"); err == nil {
			raw = ck
		}
	}
	if raw == "" {
		var body struct {
			RefreshToken string `json:"refresh_token"`
		}
		_ = c.ShouldBindJSON(&body)
		raw = body.RefreshToken
	}
	if raw == "" {
		util.ErrUnauthorized(c, "missing refresh token")
		return
	}
	var rt models.RefreshToken
	if err := s.DB.Where("token_hash = ?", util.SHA256Hex(raw)).First(&rt).Error; err != nil {
		util.ErrUnauthorized(c, "invalid refresh token")
		return
	}
	if rt.RevokedAt != nil || time.Now().After(rt.ExpiresAt) {
		util.ErrUnauthorized(c, "refresh token expired or revoked")
		return
	}
	var u models.User
	if err := s.DB.Where("id = ?", rt.UserID).First(&u).Error; err != nil {
		util.ErrUnauthorized(c, "user not found")
		return
	}
	// Rotate: revoke old, issue new (atomic-ish: revoke first, then issue)
	now := time.Now()
	_ = s.DB.Model(&rt).Update("revoked_at", now).Error
	access, refresh, err := s.issueTokens(c, &u)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusOK, gin.H{"user": publicUser(&u), "access_token": access, "refresh_token": refresh})
}

func (s *Service) Logout(c *gin.Context) {
	raw := c.GetHeader("X-Refresh-Token")
	if raw == "" {
		if ck, err := c.Cookie("refresh_token"); err == nil {
			raw = ck
		}
	}
	if raw != "" {
		now := time.Now()
		_ = s.DB.Model(&models.RefreshToken{}).Where("token_hash = ?", util.SHA256Hex(raw)).Update("revoked_at", now).Error
	}
	c.SetCookie("refresh_token", "", -1, "/", "", s.Cfg.IsProd(), true)
	util.OK(c, http.StatusOK, gin.H{"message": "logged out"})
}

func (s *Service) VerifyEmail(c *gin.Context) {
	var body struct {
		Token string `json:"token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		// Also accept ?token=
		body.Token = c.Query("token")
		if body.Token == "" {
			util.ErrValidation(c, "token is required")
			return
		}
	}
	var t models.EmailVerificationToken
	if err := s.DB.Where("token_hash = ?", util.SHA256Hex(body.Token)).First(&t).Error; err != nil {
		util.Err(c, http.StatusBadRequest, "invalid_token", "invalid verification token")
		return
	}
	if t.UsedAt != nil || time.Now().After(t.ExpiresAt) {
		util.Err(c, http.StatusBadRequest, "invalid_token", "verification token expired or already used")
		return
	}
	now := time.Now()
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&t).Update("used_at", now).Error; err != nil {
			return err
		}
		return tx.Model(&models.User{}).Where("id = ?", t.UserID).Update("email_verified_at", now).Error
	})
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusOK, gin.H{"message": "email verified"})
}

func (s *Service) ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	var u models.User
	if err := s.DB.Where("email = ?", body.Email).First(&u).Error; err != nil {
		// Do not reveal whether the email exists.
		util.OK(c, http.StatusOK, gin.H{"message": "if the email exists, a reset link was requested"})
		return
	}
	tok, _ := util.RandomToken(24)
	_ = s.DB.Create(&models.PasswordResetToken{
		ID: util.NewID(), UserID: u.ID, TokenHash: util.SHA256Hex(tok),
		ExpiresAt: time.Now().Add(1 * time.Hour),
	}).Error
	s.Mailer.SendReset(u.Email, tok)
	util.OK(c, http.StatusOK, gin.H{"message": "if the email exists, a reset link was requested"})
}

func (s *Service) ResetPassword(c *gin.Context) {
	var body struct {
		Token           string `json:"token" binding:"required"`
		Password        string `json:"password" binding:"required"`
		PasswordConfirm string `json:"password_confirmation" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		util.ErrValidation(c, err.Error())
		return
	}
	if msg := util.ValidPassword(body.Password); msg != "" {
		util.ErrValidation(c, msg)
		return
	}
	if body.Password != body.PasswordConfirm {
		util.ErrValidation(c, "password confirmation does not match")
		return
	}
	var t models.PasswordResetToken
	if err := s.DB.Where("token_hash = ?", util.SHA256Hex(body.Token)).First(&t).Error; err != nil {
		util.Err(c, http.StatusBadRequest, "invalid_token", "invalid reset token")
		return
	}
	if t.UsedAt != nil || time.Now().After(t.ExpiresAt) {
		util.Err(c, http.StatusBadRequest, "invalid_token", "reset token expired or already used")
		return
	}
	hash, err := util.HashPassword(body.Password)
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	now := time.Now()
	err = s.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&t).Update("used_at", now).Error; err != nil {
			return err
		}
		if err := tx.Model(&models.User{}).Where("id = ?", t.UserID).Update("password_hash", hash).Error; err != nil {
			return err
		}
		// Revoke all refresh tokens for this user
		return tx.Model(&models.RefreshToken{}).Where("user_id = ? AND revoked_at IS NULL", t.UserID).Update("revoked_at", now).Error
	})
	if err != nil {
		util.ErrInternal(c, err.Error())
		return
	}
	util.OK(c, http.StatusOK, gin.H{"message": "password reset successful"})
}

func (s *Service) Me(c *gin.Context) {
	var u models.User
	if err := s.DB.Where("id = ?", util.CtxUserID(c)).First(&u).Error; err != nil {
		util.ErrNotFound(c, "user not found")
		return
	}
	util.OK(c, http.StatusOK, publicUser(&u))
}

var _ = errors.New
var _ = fmt.Sprint
