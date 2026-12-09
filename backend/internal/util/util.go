package util

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// ---- envelope ----
func OK(c *gin.Context, status int, data interface{}) {
	c.JSON(status, gin.H{"data": data, "error": nil})
}
func OKMeta(c *gin.Context, status int, data interface{}, meta interface{}) {
	c.JSON(status, gin.H{"data": data, "error": nil, "meta": meta})
}
func Err(c *gin.Context, status int, code, msg string) {
	c.JSON(status, gin.H{"data": nil, "error": gin.H{"code": code, "message": msg}})
}
func ErrValidation(c *gin.Context, msg string) {
	Err(c, http.StatusBadRequest, "validation_error", msg)
}
func ErrUnauthorized(c *gin.Context, msg string) {
	if msg == "" {
		msg = "unauthorized"
	}
	Err(c, http.StatusUnauthorized, "unauthorized", msg)
}
func ErrForbidden(c *gin.Context, msg string) {
	if msg == "" {
		msg = "forbidden"
	}
	Err(c, http.StatusForbidden, "forbidden", msg)
}
func ErrNotFound(c *gin.Context, msg string) {
	if msg == "" {
		msg = "not found"
	}
	Err(c, http.StatusNotFound, "not_found", msg)
}
func ErrInternal(c *gin.Context, msg string) {
	Err(c, http.StatusInternalServerError, "internal_error", msg)
}

// ---- pagination ----
type Page struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

func ParsePage(c *gin.Context) (int, int) {
	p, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	l, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if p < 1 {
		p = 1
	}
	if l < 1 {
		l = 20
	}
	if l > 100 {
		l = 100
	}
	return p, l
}
func Offset(p, l int) int { return (p - 1) * l }

// ---- ids / tokens ----
func NewID() string { return uuid.NewString() }
func RandomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func SHA256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// ---- passwords ----
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(b), err
}
func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func ValidEmail(e string) bool { return emailRe.MatchString(strings.TrimSpace(e)) }
func ValidPassword(pw string) string {
	if len(pw) < 8 {
		return "password must be at least 8 characters"
	}
	hasLetter, hasDigit := false, false
	for _, ch := range pw {
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			hasLetter = true
		}
		if ch >= '0' && ch <= '9' {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "password must contain at least one letter and one digit"
	}
	return ""
}

// ---- JWT ----
type Claims struct {
	UserID string `json:"sub"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

func SignAccess(secret, userID, email, role string, ttl time.Duration) (string, error) {
	now := time.Now()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: userID, Email: email, Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.NewString(),
		},
	})
	return t.SignedString([]byte(secret))
}
func ParseAccess(secret, token string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	cl, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return cl, nil
}

// ---- context helpers ----
func CtxUserID(c *gin.Context) string { v, _ := c.Get("userID"); s, _ := v.(string); return s }
func CtxRole(c *gin.Context) string   { v, _ := c.Get("role"); s, _ := v.(string); return s }
func CtxEmail(c *gin.Context) string  { v, _ := c.Get("email"); s, _ := v.(string); return s }

// ---- money: integer IDR, never float ----
func QRISFee(amountIDR int64) int64 {
	// 0.7% + Rp300, integer arithmetic
	return amountIDR*7/1000 + 300
}
