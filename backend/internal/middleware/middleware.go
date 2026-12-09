package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/nexora/backend/internal/cache"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/util"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID")
		if id == "" {
			id = uuid.NewString()
		}
		c.Set("requestID", id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

func JSONLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("http",
			"request_id", c.GetString("requestID"),
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds(),
			"ip", c.ClientIP())
	}
}

func CORS(origins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		// The frontend always sends credentials: "include", and browsers
		// reject Access-Control-Allow-Origin: "*" when credentials are
		// included. So echo the request Origin back instead of "*".
		// With CORS_ORIGINS="*" (dev default) any localhost/dev origin is
		// echoed; with an explicit list, only listed origins are echoed.
		allow := ""
		if origins == "*" {
			allow = origin
		} else if origin != "" {
			for _, o := range strings.Split(origins, ",") {
				if strings.TrimSpace(o) == origin {
					allow = origin
					break
				}
			}
		}
		if allow != "" {
			c.Header("Access-Control-Allow-Origin", allow)
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
		c.Header("Access-Control-Allow-Credentials", "true")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func Auth(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var token string
		if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") {
			token = strings.TrimPrefix(h, "Bearer ")
		}
		if token == "" {
			util.ErrUnauthorized(c, "missing access token")
			c.Abort()
			return
		}
		cl, err := util.ParseAccess(cfg.JWTSecret, token)
		if err != nil {
			util.ErrUnauthorized(c, "invalid or expired access token")
			c.Abort()
			return
		}
		c.Set("userID", cl.UserID)
		c.Set("email", cl.Email)
		c.Set("role", cl.Role)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if util.CtxRole(c) != "ADMIN" {
			util.ErrForbidden(c, "admin role required")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimit: fixed-window counter in Cache (Redis or in-memory fallback).
func RateLimit(ch cache.Cache, keyPrefix string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyPrefix + ":" + c.ClientIP()
		n, err := ch.Incr(context.Background(), key, window)
		if err == nil && n > int64(limit) {
			util.Err(c, http.StatusTooManyRequests, "rate_limited", "too many requests, try again later")
			c.Abort()
			return
		}
		c.Next()
	}
}
