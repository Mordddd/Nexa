package models

import "time"

// All IDs are UUID strings for externally exposed identifiers.
// Money is int64 IDR minor units (rupiah integer, never float).

type User struct {
	ID              string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name            string     `gorm:"type:varchar(255);not null" json:"name"`
	Email           string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	PasswordHash    string     `gorm:"type:varchar(255);not null" json:"-"`
	Role            string     `gorm:"type:varchar(20);default:'USER';index" json:"role"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Status          string     `gorm:"type:varchar(20);default:'ACTIVE';index" json:"status"` // ACTIVE | SUSPENDED
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type RefreshToken struct {
	ID        string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	TokenHash string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type EmailVerificationToken struct {
	ID        string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	TokenHash string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type PasswordResetToken struct {
	ID        string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	TokenHash string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Wallet struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);uniqueIndex;not null" json:"user_id"`
	Currency  string    `gorm:"type:varchar(10);default:'IDR'" json:"currency"`
	Balance   int64     `gorm:"not null;default:0" json:"balance"` // IDR integer
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Transaction is the immutable financial ledger. Never update amount/type after creation;
// status transitions only (PENDING -> COMPLETED/FAILED/CANCELLED/REFUNDED).
type Transaction struct {
	ID             string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID         string    `gorm:"type:varchar(36);index;not null" json:"user_id"`
	WalletID       string    `gorm:"type:varchar(36);index;not null" json:"wallet_id"`
	Type           string    `gorm:"type:varchar(30);index;not null" json:"type"`   // TOPUP PURCHASE CONTAINER_USAGE AI_USAGE REFUND ADJUSTMENT
	Status         string    `gorm:"type:varchar(20);index;not null" json:"status"` // PENDING COMPLETED FAILED CANCELLED REFUNDED
	Amount         int64     `gorm:"not null" json:"amount"`                        // signed IDR: + credit, - debit
	Currency       string    `gorm:"type:varchar(10);default:'IDR'" json:"currency"`
	Description    string    `gorm:"type:text" json:"description"`
	ReferenceID    string    `gorm:"type:varchar(255);index" json:"reference_id"`
	IdempotencyKey string    `gorm:"type:varchar(255);uniqueIndex" json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PaymentSession struct {
	ID                string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	TransactionID     string     `gorm:"type:varchar(36);index;not null" json:"transaction_id"`
	Provider          string     `gorm:"type:varchar(50);not null" json:"provider"` // sumopod | mock
	ProviderReference string     `gorm:"type:varchar(255);index" json:"provider_reference"`
	CheckoutURL       string     `gorm:"type:text" json:"checkout_url"`
	PaymentCode       string     `gorm:"type:varchar(255)" json:"payment_code"`
	Status            string     `gorm:"type:varchar(20);index;default:'PENDING'" json:"status"`
	ExpiresAt         *time.Time `json:"expires_at"`
	CreatedAt         time.Time  `json:"created_at"`
}

type PaymentWebhookEvent struct {
	ID          string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Provider    string     `gorm:"type:varchar(50);index;not null" json:"provider"`
	EventID     string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"event_id"`
	Payload     string     `gorm:"type:text" json:"payload"`
	ProcessedAt *time.Time `json:"processed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Container struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID      string    `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Name        string    `gorm:"type:varchar(100);not null" json:"name"`
	Image       string    `gorm:"type:varchar(255);not null" json:"image"`
	ImageTag    string    `gorm:"type:varchar(100);default:'latest'" json:"image_tag"`
	RuntimeID   string    `gorm:"type:varchar(255)" json:"runtime_id"`
	Runtime     string    `gorm:"type:varchar(20);default:'simulated'" json:"runtime"`     // docker | simulated
	Status      string    `gorm:"type:varchar(20);index;default:'Creating'" json:"status"` // Creating Deploying Running Stopped Failed Terminated
	CPULimit    float64   `gorm:"not null;default:0.5" json:"cpu_limit"`
	MemoryLimit int       `gorm:"not null;default:512" json:"memory_limit"` // MB
	PortMapping string    `gorm:"type:varchar(100)" json:"port_mapping"`
	EnvVars     string    `gorm:"type:text" json:"-"` // JSON, never returned raw
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ContainerLog struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ContainerID string    `gorm:"type:varchar(36);index;not null" json:"container_id"`
	LogLevel    string    `gorm:"type:varchar(20);default:'INFO'" json:"log_level"`
	Message     string    `gorm:"type:text" json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

type ContainerUsage struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ContainerID string    `gorm:"type:varchar(36);index;not null" json:"container_id"`
	CPUUsage    float64   `json:"cpu_usage"`    // percent
	MemoryUsage float64   `json:"memory_usage"` // MB
	RecordedAt  time.Time `json:"recorded_at"`
}

type AIProvider struct {
	ID            string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name          string    `gorm:"type:varchar(100);not null" json:"name"`
	ProviderType  string    `gorm:"type:varchar(50);not null" json:"provider_type"` // openai_compatible | mock
	Configuration string    `gorm:"type:text" json:"-"`
	Status        string    `gorm:"type:varchar(20);default:'ACTIVE'" json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type AIModel struct {
	ID                   string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ProviderID           string    `gorm:"type:varchar(36);index;not null" json:"provider_id"`
	Name                 string    `gorm:"type:varchar(255);not null" json:"name"`
	ModelIdentifier      string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"model_identifier"`
	Category             string    `gorm:"type:varchar(50);index;not null" json:"category"` // Chat Coding Image Embeddings STT TTS Agents
	PricingConfiguration string    `gorm:"type:text" json:"pricing_configuration"`          // JSON {input_per_1k_idr, output_per_1k_idr, per_request_idr}
	Description          string    `gorm:"type:text" json:"description"`
	Enabled              bool      `gorm:"default:true" json:"enabled"`
	CreatedAt            time.Time `json:"created_at"`
}

type AIAPIKey struct {
	ID         string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID     string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	KeyHash    string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"`
	KeyPrefix  string     `gorm:"type:varchar(20)" json:"key_prefix"`
	Name       string     `gorm:"type:varchar(100)" json:"name"`
	LastUsedAt *time.Time `json:"last_used_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type AIUsage struct {
	ID           string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID       string    `gorm:"type:varchar(36);index;not null" json:"user_id"`
	ModelID      string    `gorm:"type:varchar(36);index" json:"model_id"`
	InputTokens  int       `json:"input_tokens"`
	OutputTokens int       `json:"output_tokens"`
	Cost         int64     `json:"cost"` // IDR integer
	Status       string    `gorm:"type:varchar(20);default:'COMPLETED'" json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type AIConversation struct {
	ID        string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string    `gorm:"type:varchar(36);index;not null" json:"user_id"`
	ModelID   string    `gorm:"type:varchar(36);index" json:"model_id"`
	Title     string    `gorm:"type:varchar(255)" json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type AIMessage struct {
	ID             string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ConversationID string    `gorm:"type:varchar(36);index;not null" json:"conversation_id"`
	Role           string    `gorm:"type:varchar(20);not null" json:"role"`
	Content        string    `gorm:"type:text;not null" json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}

type MarketplaceProduct struct {
	ID            string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name          string    `gorm:"type:varchar(255);not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	ProductType   string    `gorm:"type:varchar(50);not null" json:"product_type"` // subscription | pay_as_you_go | fixed_credit | api_access
	Price         int64     `gorm:"not null;default:0" json:"price"`               // IDR integer
	Configuration string    `gorm:"type:text" json:"configuration"`
	Enabled       bool      `gorm:"default:true" json:"enabled"`
	CreatedAt     time.Time `json:"created_at"`
}

type Subscription struct {
	ID        string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	ProductID string     `gorm:"type:varchar(36);index;not null" json:"product_id"`
	Status    string     `gorm:"type:varchar(20);default:'ACTIVE'" json:"status"`
	StartsAt  time.Time  `json:"starts_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type Notification struct {
	ID        string     `gorm:"primaryKey;type:varchar(36)" json:"id"`
	UserID    string     `gorm:"type:varchar(36);index;not null" json:"user_id"`
	Title     string     `gorm:"type:varchar(255);not null" json:"title"`
	Message   string     `gorm:"type:text" json:"message"`
	Type      string     `gorm:"type:varchar(50);default:'INFO'" json:"type"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type AuditLog struct {
	ID         string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	ActorID    string    `gorm:"type:varchar(36);index" json:"actor_id"`
	Action     string    `gorm:"type:varchar(100);index;not null" json:"action"`
	EntityType string    `gorm:"type:varchar(100)" json:"entity_type"`
	EntityID   string    `gorm:"type:varchar(36)" json:"entity_id"`
	Metadata   string    `gorm:"type:text" json:"metadata"`
	CreatedAt  time.Time `json:"created_at"`
}
