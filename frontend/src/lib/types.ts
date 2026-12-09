export interface ApiError { message: string; code?: string }
export interface User { id: string; name: string; email: string; role: "USER" | "ADMIN"; email_verified_at?: string | null; status?: string; created_at?: string }
export interface Wallet { id: string; user_id: string; currency: string; balance: number; total_topups?: number; total_spending?: number }
export interface Transaction { id: string; user_id?: string; wallet_id?: string; type: "TOPUP"|"PURCHASE"|"CONTAINER_USAGE"|"AI_USAGE"|"REFUND"|"ADJUSTMENT"|string; status: "PENDING"|"COMPLETED"|"FAILED"|"CANCELLED"|"REFUNDED"|string; amount: number; currency: string; description?: string; reference_id?: string; created_at: string; updated_at?: string }
export interface Payment { id: string; transaction_id?: string; provider?: string; provider_reference?: string; checkout_url?: string; payment_link_url?: string; payment_code?: string; status: string; expires_at?: string }
export interface ContainerItem { id: string; name: string; image: string; image_tag?: string; tag?: string; runtime_id?: string; status: string; cpu_limit?: number; memory_limit?: number; cpu_usage?: number; memory_usage?: number; port?: number; port_mapping?: string | Record<string, unknown>; created_at: string; uptime?: string }
export interface ContainerLog { id?: string; container_id?: string; log_level?: string; level?: string; message: string; created_at?: string }
export interface ContainerUsagePoint { recorded_at: string; cpu_usage: number; memory_usage: number }
export interface AiModel { id: string; name: string; model_identifier?: string; provider?: string; category?: string; pricing?: Record<string, number>; input_price_per_1k?: number; output_price_per_1k?: number; enabled?: boolean }
export interface AiUsageRow { id?: string; model_id?: string; model?: string; input_tokens: number; output_tokens: number; cost: number; created_at?: string }
export interface AiApiKey { id: string; name: string; key?: string; prefix?: string; last_used_at?: string | null; revoked_at?: string | null; created_at: string }
export interface Product { id: string; name: string; description: string; product_type?: string; type?: string; price: number; currency?: string; category?: string; configuration?: Record<string, unknown>; enabled?: boolean; provider?: string; model_identifier?: string }
export interface Subscription { id: string; product_id: string; product?: Product; status: string; starts_at?: string; expires_at?: string }
export interface NotificationItem { id: string; title: string; message: string; type?: string; read_at?: string | null; created_at: string }
export interface AdminAnalytics { total_users?: number; active_users?: number; total_transactions?: number; total_revenue?: number; active_containers?: number; ai_usage?: number; [k: string]: unknown }
export interface ChatMessage { role: "user" | "assistant"; content: string }
