-- NEXORA CLOUD - 0001_init.sql (PostgreSQL, idempotent)
-- Money: BIGINT IDR integer, never float. IDs: UUID text (uuid-ossp not required).
CREATE TABLE IF NOT EXISTS users (
  id VARCHAR(36) PRIMARY KEY, name VARCHAR(255) NOT NULL, email VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL, role VARCHAR(20) NOT NULL DEFAULT 'USER',
  email_verified_at TIMESTAMPTZ, status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE TABLE IF NOT EXISTS refresh_tokens (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash VARCHAR(255) NOT NULL UNIQUE, expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user ON refresh_tokens(user_id);
CREATE TABLE IF NOT EXISTS email_verification_tokens (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash VARCHAR(255) NOT NULL UNIQUE, expires_at TIMESTAMPTZ NOT NULL,
  used_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS password_reset_tokens (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash VARCHAR(255) NOT NULL UNIQUE, expires_at TIMESTAMPTZ NOT NULL,
  used_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS wallets (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
  currency VARCHAR(10) NOT NULL DEFAULT 'IDR', balance BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS transactions (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  wallet_id VARCHAR(36) NOT NULL REFERENCES wallets(id),
  type VARCHAR(30) NOT NULL, status VARCHAR(20) NOT NULL, amount BIGINT NOT NULL,
  currency VARCHAR(10) NOT NULL DEFAULT 'IDR', description TEXT, reference_id VARCHAR(255),
  idempotency_key VARCHAR(255) UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tx_user ON transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_tx_type ON transactions(type);
CREATE TABLE IF NOT EXISTS payment_sessions (
  id VARCHAR(36) PRIMARY KEY, transaction_id VARCHAR(36) NOT NULL REFERENCES transactions(id),
  provider VARCHAR(50) NOT NULL, provider_reference VARCHAR(255), checkout_url TEXT,
  payment_code VARCHAR(255), status VARCHAR(20) NOT NULL DEFAULT 'PENDING',
  expires_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_ps_tx ON payment_sessions(transaction_id);
CREATE TABLE IF NOT EXISTS payment_webhook_events (
  id VARCHAR(36) PRIMARY KEY, provider VARCHAR(50) NOT NULL, event_id VARCHAR(255) NOT NULL UNIQUE,
  payload TEXT, processed_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS containers (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name VARCHAR(100) NOT NULL, image VARCHAR(255) NOT NULL, image_tag VARCHAR(100) NOT NULL DEFAULT 'latest',
  runtime_id VARCHAR(255), runtime VARCHAR(20) NOT NULL DEFAULT 'simulated',
  status VARCHAR(20) NOT NULL DEFAULT 'Creating', cpu_limit DOUBLE PRECISION NOT NULL DEFAULT 0.5,
  memory_limit INTEGER NOT NULL DEFAULT 512, port_mapping VARCHAR(100), env_vars TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_containers_user ON containers(user_id);
CREATE TABLE IF NOT EXISTS container_logs (
  id VARCHAR(36) PRIMARY KEY, container_id VARCHAR(36) NOT NULL REFERENCES containers(id) ON DELETE CASCADE,
  log_level VARCHAR(20) NOT NULL DEFAULT 'INFO', message TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_clog_container ON container_logs(container_id);
CREATE TABLE IF NOT EXISTS container_usage (
  id VARCHAR(36) PRIMARY KEY, container_id VARCHAR(36) NOT NULL REFERENCES containers(id) ON DELETE CASCADE,
  cpu_usage DOUBLE PRECISION, memory_usage DOUBLE PRECISION,
  recorded_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cusage_container ON container_usage(container_id);
CREATE TABLE IF NOT EXISTS ai_providers (
  id VARCHAR(36) PRIMARY KEY, name VARCHAR(100) NOT NULL, provider_type VARCHAR(50) NOT NULL,
  configuration TEXT, status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS ai_models (
  id VARCHAR(36) PRIMARY KEY, provider_id VARCHAR(36) NOT NULL REFERENCES ai_providers(id),
  name VARCHAR(255) NOT NULL, model_identifier VARCHAR(255) NOT NULL UNIQUE,
  category VARCHAR(50) NOT NULL, pricing_configuration TEXT, description TEXT,
  enabled BOOLEAN NOT NULL DEFAULT TRUE, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS ai_api_keys (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  key_hash VARCHAR(255) NOT NULL UNIQUE, key_prefix VARCHAR(20), name VARCHAR(100),
  last_used_at TIMESTAMPTZ, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS ai_usage (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  model_id VARCHAR(36) REFERENCES ai_models(id), input_tokens INTEGER NOT NULL DEFAULT 0,
  output_tokens INTEGER NOT NULL DEFAULT 0, cost BIGINT NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'COMPLETED', created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_aiusage_user ON ai_usage(user_id);
CREATE TABLE IF NOT EXISTS ai_conversations (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  model_id VARCHAR(36) REFERENCES ai_models(id), title VARCHAR(255),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS ai_messages (
  id VARCHAR(36) PRIMARY KEY, conversation_id VARCHAR(36) NOT NULL REFERENCES ai_conversations(id) ON DELETE CASCADE,
  role VARCHAR(20) NOT NULL, content TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS marketplace_products (
  id VARCHAR(36) PRIMARY KEY, name VARCHAR(255) NOT NULL, description TEXT,
  product_type VARCHAR(50) NOT NULL, price BIGINT NOT NULL DEFAULT 0,
  configuration TEXT, enabled BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS subscriptions (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  product_id VARCHAR(36) NOT NULL REFERENCES marketplace_products(id),
  status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE', starts_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS notifications (
  id VARCHAR(36) PRIMARY KEY, user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title VARCHAR(255) NOT NULL, message TEXT, type VARCHAR(50) NOT NULL DEFAULT 'INFO',
  read_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notif_user ON notifications(user_id);
CREATE TABLE IF NOT EXISTS audit_logs (
  id VARCHAR(36) PRIMARY KEY, actor_id VARCHAR(36), action VARCHAR(100) NOT NULL,
  entity_type VARCHAR(100), entity_id VARCHAR(36), metadata TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_actor ON audit_logs(actor_id);
