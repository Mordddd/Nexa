package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nexora/backend/internal/cache"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/middleware"
	"github.com/nexora/backend/internal/modules/admin"
	"github.com/nexora/backend/internal/modules/ai"
	"github.com/nexora/backend/internal/modules/auth"
	"github.com/nexora/backend/internal/modules/containers"
	"github.com/nexora/backend/internal/modules/marketplace"
	"github.com/nexora/backend/internal/modules/notifications"
	"github.com/nexora/backend/internal/modules/payments"
	"github.com/nexora/backend/internal/modules/wallet"
	"github.com/nexora/backend/internal/runtime"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

type Deps struct {
	DB      *gorm.DB
	Cfg     *config.Config
	Cache   cache.Cache
	Runtime runtime.Runtime
}

func NewRouter(d Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestID())
	r.Use(middleware.JSONLogger())
	r.Use(middleware.CORS(d.Cfg.CORSOrigins))

	walletSvc := wallet.New(d.DB)
	notifySvc := notifications.New(d.DB)
	authSvc := auth.New(d.DB, d.Cfg)
	paySvc := payments.New(d.DB, d.Cfg, walletSvc, notifySvc)
	contSvc := containers.New(d.DB, d.Runtime, notifySvc)
	marketSvc := marketplace.New(d.DB, walletSvc)
	aiSvc := ai.New(d.DB, d.Cfg, walletSvc)
	adminSvc := admin.New(d.DB)

	walletH := wallet.NewHandler(walletSvc)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "nexora-api", "time": time.Now().UTC()})
	})

	v1 := r.Group("/api/v1")
	// Auth (login rate-limited)
	v1.POST("/auth/register", authSvc.Register)
	v1.POST("/auth/login", middleware.RateLimit(d.Cache, "login", 10, time.Minute), authSvc.Login)
	v1.POST("/auth/refresh", authSvc.Refresh)
	v1.POST("/auth/logout", authSvc.Logout)
	v1.POST("/auth/forgot-password", authSvc.ForgotPassword)
	v1.POST("/auth/reset-password", authSvc.ResetPassword)
	v1.POST("/auth/verify-email", authSvc.VerifyEmail)

	// Webhooks are public (verified by signature/token inside the handler)
	v1.POST("/payments/webhooks/sumopod", func(c *gin.Context) { paySvc.HandleWebhook(c, "sumopod") })
	v1.POST("/payments/webhooks/mock", func(c *gin.Context) { paySvc.HandleWebhook(c, "mock") })
	v1.POST("/payments/webhooks/:provider", func(c *gin.Context) { paySvc.HandleWebhook(c, c.Param("provider")) })

	authd := v1.Group("")
	authd.Use(middleware.Auth(d.Cfg))
	authd.Use(middleware.RateLimit(d.Cache, "api", 300, time.Minute))

	authd.GET("/auth/me", authSvc.Me)

	// Wallet
	authd.GET("/wallet", walletH.GetWallet)
	authd.GET("/wallet/transactions", walletH.ListTransactions)
	authd.POST("/wallet/topups", paySvc.CreateTopup)

	// Payments
	authd.POST("/payments/create", paySvc.CreatePayment)
	authd.GET("/payments/:id", paySvc.GetPayment)
	authd.POST("/payments/mock/confirm", paySvc.MockConfirm)

	// Containers
	authd.GET("/containers/templates", contSvc.Templates)
	authd.GET("/containers", contSvc.List)
	authd.POST("/containers", contSvc.Create)
	authd.GET("/containers/:id", contSvc.Get)
	authd.POST("/containers/:id/start", contSvc.Start)
	authd.POST("/containers/:id/stop", contSvc.Stop)
	authd.POST("/containers/:id/restart", contSvc.Restart)
	authd.DELETE("/containers/:id", contSvc.Delete)
	authd.GET("/containers/:id/logs", contSvc.Logs)
	authd.GET("/containers/:id/usage", contSvc.Usage)

	// AI
	authd.GET("/ai/models", aiSvc.ListModels)
	authd.POST("/ai/chat", aiSvc.Chat)
	authd.GET("/ai/conversations", aiSvc.ListConversations)
	authd.GET("/ai/usage", aiSvc.ListUsage)
	authd.POST("/ai/api-keys", aiSvc.CreateAPIKey)
	authd.GET("/ai/api-keys", aiSvc.ListAPIKeys)
	authd.DELETE("/ai/api-keys/:id", aiSvc.DeleteAPIKey)

	// Marketplace
	authd.GET("/marketplace/products", marketSvc.ListProducts)
	authd.GET("/marketplace/products/:id", marketSvc.GetProduct)
	authd.POST("/marketplace/purchase", marketSvc.Purchase)
	authd.GET("/marketplace/subscriptions", marketSvc.ListSubscriptions)

	// Notifications
	authd.GET("/notifications", notifySvc.List)
	authd.POST("/notifications/:id/read", notifySvc.MarkRead)

	// Admin
	adminG := authd.Group("/admin")
	adminG.Use(middleware.AdminOnly())
	adminG.GET("/users", adminSvc.ListUsers)
	adminG.GET("/transactions", adminSvc.ListTransactions)
	adminG.GET("/containers", adminSvc.ListContainers)
	adminG.GET("/analytics", adminSvc.Analytics)
	adminG.POST("/marketplace/products", marketSvc.AdminCreateProduct)
	adminG.PATCH("/marketplace/products/:id", marketSvc.AdminUpdateProduct)
	adminG.PATCH("/users/:id/status", adminSvc.SuspendUser)

	r.NoRoute(func(c *gin.Context) { util.ErrNotFound(c, "route not found") })
	return r
}
