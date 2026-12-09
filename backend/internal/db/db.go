package db

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sort"
	"strings"

	"github.com/glebarez/sqlite"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens Postgres when DATABASE_URL is set (or DATABASE_DRIVER=postgres),
// otherwise a dev-only SQLite file (DATABASE_DRIVER=sqlite or empty).
// SQLite is LOCAL DEVELOPMENT ONLY; production is PostgreSQL.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	if cfg.UsePostgres() {
		slog.Info("db: connecting to PostgreSQL")
		return gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	}
	path := cfg.DatabaseURL
	if path == "" {
		path = "nexora-dev.db"
	}
	// DATABASE_URL may be a file path in sqlite mode
	if strings.HasPrefix(path, "postgres") {
		path = "nexora-dev.db"
	}
	slog.Info("db: using SQLite fallback (LOCAL DEV ONLY, production is PostgreSQL)", "file", path)
	// glebarez/sqlite (modernc.org/sqlite, pure Go, no CGO) so the dev
	// fallback also works on Windows without a C compiler, where the
	// mattn/go-sqlite3 driver used by gorm.io/driver/sqlite fails with
	// "Binary was compiled with 'CGO_ENABLED=0'".
	return gorm.Open(sqlite.Open("file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
}

func allModels() []interface{} {
	return []interface{}{
		&models.User{}, &models.RefreshToken{}, &models.EmailVerificationToken{}, &models.PasswordResetToken{},
		&models.Wallet{}, &models.Transaction{}, &models.PaymentSession{}, &models.PaymentWebhookEvent{},
		&models.Container{}, &models.ContainerLog{}, &models.ContainerUsage{},
		&models.AIProvider{}, &models.AIModel{}, &models.AIAPIKey{}, &models.AIUsage{},
		&models.AIConversation{}, &models.AIMessage{},
		&models.MarketplaceProduct{}, &models.Subscription{}, &models.Notification{}, &models.AuditLog{},
	}
}

// Migrate applies the SQL migrations in backend/migrations/*.sql on
// Postgres when the files are present next to the working directory,
// then always runs GORM AutoMigrate so the schema is guaranteed to
// match the models on both Postgres and SQLite. SQL files are the
// authoritative, reviewable schema (Postgres dialect, idempotent).
func Migrate(d *gorm.DB, cfg *config.Config) error {
	if cfg.UsePostgres() {
		for _, dir := range []string{"migrations", "backend/migrations", "../migrations"} {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			var names []string
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".sql") {
					names = append(names, e.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				b, err := os.ReadFile(dir + "/" + name)
				if err != nil {
					return err
				}
				if err := d.Exec(string(b)).Error; err != nil {
					return fmt.Errorf("migration %s: %w", name, err)
				}
				slog.Info("db: migration applied", "file", name)
			}
			break
		}
	}
	return d.AutoMigrate(allModels()...)
}

// Seed creates the admin user, AI providers/models and marketplace products
// idempotently. All dashboard numbers are computed from
// these DB rows, never hardcoded fake metrics.
//
// NOTE: do NOT use GORM FirstOrCreate here with a struct that already has
// a random ID set: GORM searches by that primary key, finds nothing, then
// tries to INSERT and collides on the unique email/name (this crashed the
// second server start on an existing DB with "UNIQUE constraint failed:
// users.email"). Every seed below does an explicit First by the unique
// field and only Creates when ErrRecordNotFound.
func Seed(d *gorm.DB, cfg *config.Config) error {
	// Admin: find by email, create only if missing.
	var admin models.User
	if err := d.Where("email = ?", cfg.AdminEmail).First(&admin).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		pw, err := util.HashPassword(cfg.AdminPassword)
		if err != nil {
			return err
		}
		now := timeNow()
		admin = models.User{ID: util.NewID(), Name: "Nexora Admin", Email: cfg.AdminEmail, PasswordHash: pw, Role: "ADMIN", Status: "ACTIVE", EmailVerifiedAt: &now}
		if err := d.Create(&admin).Error; err != nil {
			return err
		}
	}
	// Ensure admin wallet exists
	var adminWallet models.Wallet
	if err := d.Where("user_id = ?", admin.ID).First(&adminWallet).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := d.Create(&models.Wallet{ID: util.NewID(), UserID: admin.ID, Currency: "IDR", Balance: 0}).Error; err != nil {
			return err
		}
	}

	// AI providers: find by name, create only if missing, and reuse the
	// existing ID so models keep pointing at the same provider row.
	findOrCreateProvider := func(name, ptype string) (models.AIProvider, error) {
		var p models.AIProvider
		if err := d.Where("name = ?", name).First(&p).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return p, err
			}
			p = models.AIProvider{ID: util.NewID(), Name: name, ProviderType: ptype, Status: "ACTIVE"}
			if err := d.Create(&p).Error; err != nil {
				return p, err
			}
		}
		return p, nil
	}
	mockProv, err := findOrCreateProvider("Nexora Mock AI", "mock")
	if err != nil {
		return err
	}
	openAIProv, err := findOrCreateProvider("OpenAI-compatible", "openai_compatible")
	if err != nil {
		return err
	}

	type modelSeed struct {
		name, ident, cat, desc, pricing string
		prov                            string
	}
	models_ := []modelSeed{
		{"Nexora Chat", "nexora-chat", "Chat", "General chat model (mock, billed at mock rates).", `{"input_per_1k_idr":150,"output_per_1k_idr":300,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Chat Pro", "nexora-chat-pro", "Chat", "Larger chat model for long conversations (mock).", `{"input_per_1k_idr":400,"output_per_1k_idr":800,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Code", "nexora-code", "Coding", "Coding assistant for code generation and review (mock).", `{"input_per_1k_idr":300,"output_per_1k_idr":600,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Vision", "nexora-vision", "Image", "Image generation model (mock, per-request pricing).", `{"input_per_1k_idr":0,"output_per_1k_idr":0,"per_request_idr":2500}`, mockProv.ID},
		{"Nexora Embed", "nexora-embed", "Embeddings", "Text embeddings for search and RAG (mock).", `{"input_per_1k_idr":50,"output_per_1k_idr":0,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Transcribe", "nexora-transcribe", "STT", "Speech-to-text (mock).", `{"input_per_1k_idr":200,"output_per_1k_idr":0,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Voice", "nexora-voice", "TTS", "Text-to-speech (mock).", `{"input_per_1k_idr":0,"output_per_1k_idr":500,"per_request_idr":0}`, mockProv.ID},
		{"Nexora Agent", "nexora-agent", "Agents", "Autonomous agent model (mock).", `{"input_per_1k_idr":500,"output_per_1k_idr":1000,"per_request_idr":0}`, mockProv.ID},
		{"GPT-compatible Chat", "gpt-4o-mini", "Chat", "OpenAI-compatible chat model. Available only when OPENAI_API_KEY is configured.", `{"input_per_1k_idr":600,"output_per_1k_idr":1200,"per_request_idr":0}`, openAIProv.ID},
	}
	for _, m := range models_ {
		var existing models.AIModel
		if err := d.Where("model_identifier = ?", m.ident).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := d.Create(&models.AIModel{
				ID: util.NewID(), ProviderID: m.prov, Name: m.name, ModelIdentifier: m.ident,
				Category: m.cat, Description: m.desc, PricingConfiguration: m.pricing, Enabled: true,
			}).Error; err != nil {
				return err
			}
		}
	}

	type prodSeed struct {
		name, desc, ptype string
		price             int64
	}
	prods := []prodSeed{
		{"Starter AI Pack", "100.000 IDR AI credit for playground and API use.", "fixed_credit", 100000},
		{"Pro AI Monthly", "Monthly subscription: priority models, higher limits.", "subscription", 149000},
		{"Team AI Monthly", "Monthly subscription for small teams.", "subscription", 499000},
		{"Pay-as-you-go Chat", "Pay per token on chat models, no subscription.", "pay_as_you_go", 0},
		{"API Access Standard", "Nexora API key access with standard rate limits.", "api_access", 99000},
	}
	for _, p := range prods {
		var existing models.MarketplaceProduct
		if err := d.Where("name = ?", p.name).First(&existing).Error; err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := d.Create(&models.MarketplaceProduct{
				ID: util.NewID(), Name: p.name, Description: p.desc, ProductType: p.ptype, Price: p.price, Enabled: true,
			}).Error; err != nil {
				return err
			}
		}
	}
	return nil
}
