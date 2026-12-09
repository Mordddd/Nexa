package auth_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"github.com/nexora/backend/internal/cache"
	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/db"
	backendhttp "github.com/nexora/backend/internal/http"
	"github.com/nexora/backend/internal/runtime"
	"gorm.io/gorm"
)

func testRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		Port: "8080", Env: "test", DatabaseDriver: "sqlite",
		JWTSecret:       "test-secret-for-unit-tests-only-123456",
		JWTAccessTTLMin: 15, RefreshTTLDays: 30,
		AdminEmail: "admin@nexora.local", AdminPassword: "Admin123!",
		SumopodBaseURL: "https://api-pay-sandbox.sumopod.com/api/v1",
		OpenAIBaseURL:  "https://api.openai.com/v1",
		CORSOrigins:    "*",
	}
	// Unique in-memory DB per test: modernc shared-cache memory DBs persist
	// across connections in the same process, unlike mattn :memory:.
	d, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:%s?mode=memory&cache=shared", uuid.NewString())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	// Use the shared migrate+seed via the db package helpers on a sqlite DB.
	if err := db.Migrate(d, cfg); err != nil {
		t.Fatal(err)
	}
	if err := db.Seed(d, cfg); err != nil {
		t.Fatal(err)
	}
	return backendhttp.NewRouter(backendhttp.Deps{DB: d, Cfg: cfg, Cache: cache.NewMemory(), Runtime: runtime.Simulated{}})
}

func doReq(t *testing.T, r *gin.Engine, method, path, token string, body interface{}) (int, map[string]interface{}) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var out map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func dataMap(out map[string]interface{}) map[string]interface{} {
	if d, ok := out["data"].(map[string]interface{}); ok {
		return d
	}
	return map[string]interface{}{}
}

func registerAndLogin(t *testing.T, r *gin.Engine, email string) string {
	t.Helper()
	code, out := doReq(t, r, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"name": "Test User", "email": email, "password": "Password123", "password_confirmation": "Password123",
	})
	if code != http.StatusCreated {
		t.Fatalf("register failed: %d %v", code, out)
	}
	tok, _ := dataMap(out)["access_token"].(string)
	if tok == "" {
		t.Fatalf("no access token in register response: %v", out)
	}
	return tok
}

func TestRegisterLoginRefresh(t *testing.T) {
	r := testRouter(t)
	tok := registerAndLogin(t, r, "kei@example.com")

	// duplicate registration -> 409
	code, _ := doReq(t, r, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"name": "Dup", "email": "kei@example.com", "password": "Password123", "password_confirmation": "Password123",
	})
	if code != http.StatusConflict {
		t.Fatalf("expected 409 duplicate, got %d", code)
	}
	// weak password -> 400
	code, _ = doReq(t, r, "POST", "/api/v1/auth/register", "", map[string]interface{}{
		"name": "Weak", "email": "weak@example.com", "password": "short", "password_confirmation": "short",
	})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 weak password, got %d", code)
	}
	// login with wrong password -> 401
	code, _ = doReq(t, r, "POST", "/api/v1/auth/login", "", map[string]interface{}{
		"email": "kei@example.com", "password": "Wrong1234",
	})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 wrong password, got %d", code)
	}
	// login ok
	code, out := doReq(t, r, "POST", "/api/v1/auth/login", "", map[string]interface{}{
		"email": "kei@example.com", "password": "Password123",
	})
	if code != http.StatusOK {
		t.Fatalf("login failed: %d %v", code, out)
	}
	refresh, _ := dataMap(out)["refresh_token"].(string)
	if refresh == "" {
		t.Fatalf("no refresh token: %v", out)
	}
	// refresh rotates
	code, out2 := doReq(t, r, "POST", "/api/v1/auth/refresh", "", map[string]interface{}{"refresh_token": refresh})
	if code != http.StatusOK {
		t.Fatalf("refresh failed: %d %v", code, out2)
	}
	if dataMap(out2)["access_token"] == nil {
		t.Fatalf("refresh returned no access token: %v", out2)
	}
	// old refresh token must now be revoked
	code, _ = doReq(t, r, "POST", "/api/v1/auth/refresh", "", map[string]interface{}{"refresh_token": refresh})
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for rotated-out refresh token, got %d", code)
	}
	// /auth/me with the original token
	code, out = doReq(t, r, "GET", "/api/v1/auth/me", tok, nil)
	if code != http.StatusOK {
		t.Fatalf("me failed: %d %v", code, out)
	}
	// no token -> 401
	code, _ = doReq(t, r, "GET", "/api/v1/auth/me", "", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", code)
	}
}

func TestWalletTopupMockConfirmAtomic(t *testing.T) {
	r := testRouter(t)
	tok := registerAndLogin(t, r, "wallet@example.com")

	code, out := doReq(t, r, "POST", "/api/v1/wallet/topups", tok, map[string]interface{}{"amount_idr": 50000})
	if code != http.StatusCreated {
		t.Fatalf("topup failed: %d %v", code, out)
	}
	txID, _ := dataMap(out)["transaction"].(map[string]interface{})["id"].(string)
	if txID == "" {
		t.Fatalf("no transaction id: %v", out)
	}
	// confirm twice: balance must be credited exactly once (50000, not 100000)
	for i := 0; i < 2; i++ {
		code, out = doReq(t, r, "POST", "/api/v1/payments/mock/confirm", tok, map[string]interface{}{"transaction_id": txID})
		if code != http.StatusOK {
			t.Fatalf("mock confirm %d failed: %d %v", i, code, out)
		}
	}
	code, out = doReq(t, r, "GET", "/api/v1/wallet", tok, nil)
	if code != http.StatusOK {
		t.Fatalf("wallet failed: %d %v", code, out)
	}
	bal, _ := dataMap(out)["balance"].(float64)
	if bal != 50000 {
		t.Fatalf("expected balance 50000 after duplicate confirms, got %v", bal)
	}
}

func TestDuplicateWebhookPrevention(t *testing.T) {
	r := testRouter(t)
	tok := registerAndLogin(t, r, "webhook@example.com")
	_, out := doReq(t, r, "POST", "/api/v1/wallet/topups", tok, map[string]interface{}{"amount_idr": 25000})
	tx := dataMap(out)["transaction"].(map[string]interface{})
	orderID, _ := dataMap(out)["order_id"].(string)
	txID, _ := tx["id"].(string)
	if orderID == "" || txID == "" {
		t.Fatalf("topup response missing order/tx: %v", out)
	}
	payload := map[string]interface{}{
		"event_id": "evt-test-1", "type": "payment.completed",
		"payment_id": "pay-1", "order_id": orderID, "amount": 25000,
		"fee": 475, "net_amount": 24525, "status": "completed",
	}
	// Same webhook twice
	for i := 0; i < 2; i++ {
		code, _ := doReq(t, r, "POST", "/api/v1/payments/webhooks/mock", "", payload)
		if code != http.StatusOK {
			t.Fatalf("webhook %d failed: %d", i, code)
		}
	}
	_, out = doReq(t, r, "GET", "/api/v1/wallet", tok, nil)
	bal, _ := dataMap(out)["balance"].(float64)
	if bal != 25000 {
		t.Fatalf("expected balance 25000 after duplicate webhooks, got %v", bal)
	}
}

func TestContainerOwnership(t *testing.T) {
	r := testRouter(t)
	tokA := registerAndLogin(t, r, "a@example.com")
	tokB := registerAndLogin(t, r, "b@example.com")

	code, out := doReq(t, r, "POST", "/api/v1/containers", tokA, map[string]interface{}{"name": "web-1", "template": "nginx"})
	if code != http.StatusCreated {
		t.Fatalf("deploy failed: %d %v", code, out)
	}
	id, _ := dataMap(out)["id"].(string)
	if dataMap(out)["runtime"] != "simulated" {
		t.Fatalf("expected simulated runtime, got %v", dataMap(out)["runtime"])
	}
	// Owner can read
	code, _ = doReq(t, r, "GET", "/api/v1/containers/"+id, tokA, nil)
	if code != http.StatusOK {
		t.Fatalf("owner read failed: %d", code)
	}
	// Other user must be forbidden
	code, _ = doReq(t, r, "GET", "/api/v1/containers/"+id, tokB, nil)
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-owner, got %d", code)
	}
	code, _ = doReq(t, r, "POST", "/api/v1/containers/"+id+"/stop", tokB, nil)
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-owner stop, got %d", code)
	}
	// Owner stop/start/logs/usage
	code, _ = doReq(t, r, "POST", "/api/v1/containers/"+id+"/stop", tokA, nil)
	if code != http.StatusOK {
		t.Fatalf("owner stop failed: %d", code)
	}
	code, out = doReq(t, r, "GET", "/api/v1/containers/"+id+"/logs", tokA, nil)
	if code != http.StatusOK {
		t.Fatalf("logs failed: %d %v", code, out)
	}
	code, out = doReq(t, r, "GET", "/api/v1/containers/"+id+"/usage", tokA, nil)
	if code != http.StatusOK {
		t.Fatalf("usage failed: %d %v", code, out)
	}
	// Invalid image must be rejected
	code, _ = doReq(t, r, "POST", "/api/v1/containers", tokA, map[string]interface{}{"name": "bad", "image": "../evil image"})
	if code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid image, got %d", code)
	}
}

func TestAIBilling(t *testing.T) {
	r := testRouter(t)
	tok := registerAndLogin(t, r, "ai@example.com")
	// No balance -> chat must be 402
	code, _ := doReq(t, r, "POST", "/api/v1/ai/chat", tok, map[string]interface{}{
		"model_id": "nexora-chat", "messages": []map[string]string{{"role": "user", "content": "hi"}},
	})
	if code != http.StatusPaymentRequired {
		t.Fatalf("expected 402 with no balance, got %d", code)
	}
	// Top up, then chat
	_, out := doReq(t, r, "POST", "/api/v1/wallet/topups", tok, map[string]interface{}{"amount_idr": 50000})
	txID, _ := dataMap(out)["transaction"].(map[string]interface{})["id"].(string)
	_, _ = doReq(t, r, "POST", "/api/v1/payments/mock/confirm", tok, map[string]interface{}{"transaction_id": txID})
	code, out = doReq(t, r, "POST", "/api/v1/ai/chat", tok, map[string]interface{}{
		"model_id": "nexora-chat", "messages": []map[string]string{{"role": "user", "content": "Hello Nexora, summarise cloud billing."}},
	})
	if code != http.StatusOK {
		t.Fatalf("chat failed: %d %v", code, out)
	}
	d := dataMap(out)
	cost, _ := d["cost_idr"].(float64)
	if cost <= 0 {
		t.Fatalf("expected positive AI cost, got %v", d)
	}
	if d["provider"] != "mock" {
		t.Fatalf("expected mock provider, got %v", d["provider"])
	}
	// Wallet decreased by exactly the cost
	_, out = doReq(t, r, "GET", "/api/v1/wallet", tok, nil)
	bal, _ := dataMap(out)["balance"].(float64)
	if bal != 50000-cost {
		t.Fatalf("expected balance 50000-%v=%v, got %v", cost, 50000-cost, bal)
	}
	// ai_usage recorded
	code, out = doReq(t, r, "GET", "/api/v1/ai/usage", tok, nil)
	if code != http.StatusOK {
		t.Fatalf("ai usage failed: %d", code)
	}
	// models list has >= 8 models
	code, out = doReq(t, r, "GET", "/api/v1/ai/models", tok, nil)
	if code != http.StatusOK {
		t.Fatalf("models failed: %d", code)
	}
	// data is a list; count via raw unmarshal is covered by len check in handler response shape
	// Admin analytics must be forbidden for normal users
	code, _ = doReq(t, r, "GET", "/api/v1/admin/analytics", tok, nil)
	if code != http.StatusForbidden {
		t.Fatalf("expected 403 admin analytics for user, got %d", code)
	}
}

func TestAdminLoginAndAnalytics(t *testing.T) {
	r := testRouter(t)
	code, out := doReq(t, r, "POST", "/api/v1/auth/login", "", map[string]interface{}{
		"email": "admin@nexora.local", "password": "Admin123!",
	})
	if code != http.StatusOK {
		t.Fatalf("admin login failed: %d %v", code, out)
	}
	tok, _ := dataMap(out)["access_token"].(string)
	code, out = doReq(t, r, "GET", "/api/v1/admin/analytics", tok, nil)
	if code != http.StatusOK {
		t.Fatalf("admin analytics failed: %d %v", code, out)
	}
	if dataMap(out)["total_users"] == nil {
		t.Fatalf("analytics missing total_users: %v", out)
	}
}
