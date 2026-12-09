package db

import (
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
// idempotently (FirstOrCreate). All dashboard numbers are computed from
// these DB rows, never hardcoded fake metrics.
func Seed(d *gorm.DB, cfg *config.Config) error {
	// Admin
	pw, err := util.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	admin := models.User{ID: util.NewID(), Name: "Nexora Admin", Email: cfg.AdminEmail, PasswordHash: pw, Role: "ADMIN", Status: "ACTIVE"}
	now := timeNow()
	admin.EmailVerifiedAt = &now
	if err := d.Where("email = ?", cfg.AdminEmail).FirstOrCreate(&admin).Error; err != nil {
		return err
	}
	// Ensure admin wallet exists
	_ = d.Where("user_id = ?", admin.ID).FirstOrCreate(&models.Wallet{ID: util.NewID(), UserID: admin.ID, Currency: "IDR", Balance: 0}).Error

	// AI providers
	mockProv := models.AIProvider{ID: util.NewID(), Name: "Nexora Mock AI", ProviderType: "mock", Status: "ACTIVE"}
	_ = d.Where("name = ?", "Nexora Mock AI").FirstOrCreate(&mockProv).Error
	openAIProv := models.AIProvider{ID: util.NewID(), Name: "OpenAI-compatible", ProviderType: "openai_compatible", Status: "ACTIVE"}
	_ = d.Where("name = ?", "OpenAI-compatible").FirstOrCreate(&openAIProv).Error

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
		_ = d.Where("model_identifier = ?", m.ident).FirstOrCreate(&models.AIModel{
			ID: util.NewID(), ProviderID: m.prov, Name: m.name, ModelIdentifier: m.ident,
			Category: m.cat, Description: m.desc, PricingConfiguration: m.pricing, Enabled: true,
		}).Error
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
		_ = d.Where("name = ?", p.name).FirstOrCreate(&models.MarketplaceProduct{
			ID: util.NewID(), Name: p.name, Description: p.desc, ProductType: p.ptype, Price: p.price, Enabled: true,
		}).Error
	}
	return nil
}
