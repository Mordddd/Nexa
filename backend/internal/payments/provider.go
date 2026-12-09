package payments

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/nexora/backend/internal/config"
	"github.com/nexora/backend/internal/util"
)

// PaymentProvider is the adapter boundary. Wallet logic never talks to a
// provider directly; it talks to this interface.
type PaymentProvider interface {
	Name() string
	CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error)
	GetPaymentStatus(ctx context.Context, providerRef string) (string, error)
	VerifyWebhook(secretOrToken string, headers http.Header, body []byte) (bool, error)
	CancelPayment(ctx context.Context, providerRef string) error
}

type CreatePaymentRequest struct {
	OrderID    string `json:"order_id"`
	Amount     int64  `json:"amount"` // IDR integer
	Currency   string `json:"currency"`
	MethodCode string `json:"payment_method_type_code"`
	SuccessURL string `json:"success_return_url,omitempty"`
	CancelURL  string `json:"cancel_return_url,omitempty"`
}

type CreatePaymentResponse struct {
	PaymentID      string `json:"payment_id"`
	PaymentLinkURL string `json:"payment_link_url"`
	PaymentCode    string `json:"payment_code"`
	NetAmount      int64  `json:"net_amount"`
	Status         string `json:"status"`
}

// ---------- Sumopod Sandbox Provider ----------
// VERIFIED from docs.sumopod.com (9 Dec 2026):
//
//	POST https://api-pay-sandbox.sumopod.com/api/v1/payments
//	Header: X-Api-Key: <project API key>
//	Body: {"order_id","amount","currency":"IDR","payment_method_type_code":"QRIS"}
//	Returns: payment_link_url, payment_code (per docs).
//
// QRIS only, fee 0.7% + Rp300. Sandbox = test data only, no KYC.
// No other Sumopod endpoints are invented or called.
type SumopodProvider struct {
	BaseURL string
	APIKey  string
	Client  *http.Client
}

func NewSumopod(cfg *config.Config) *SumopodProvider {
	return &SumopodProvider{BaseURL: strings.TrimSuffix(cfg.SumopodBaseURL, "/"), APIKey: cfg.SumopodAPIKey, Client: &http.Client{Timeout: 20 * time.Second}}
}
func (p *SumopodProvider) Name() string { return "sumopod" }

func (p *SumopodProvider) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"order_id": req.OrderID, "amount": req.Amount, "currency": "IDR",
		"payment_method_type_code": "QRIS",
	})
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.BaseURL+"/payments", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Key", p.APIKey)
	resp, err := p.Client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("sumopod request failed: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("sumopod returned %d: %s", resp.StatusCode, string(raw))
	}
	// Response shape varies by SDK version; parse flexibly.
	var parsed struct {
		Data struct {
			PaymentID      string `json:"payment_id"`
			PaymentLinkURL string `json:"payment_link_url"`
			PaymentCode    string `json:"payment_code"`
			NetAmount      int64  `json:"net_amount"`
			Status         string `json:"status"`
		} `json:"data"`
		PaymentID      string `json:"payment_id"`
		PaymentLinkURL string `json:"payment_link_url"`
		PaymentCode    string `json:"payment_code"`
		NetAmount      int64  `json:"net_amount"`
		Status         string `json:"status"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("sumopod response parse failed: %w", err)
	}
	out := &CreatePaymentResponse{Status: "PENDING", NetAmount: req.Amount - util.QRISFee(req.Amount)}
	if parsed.Data.PaymentID != "" {
		out.PaymentID, out.PaymentLinkURL, out.PaymentCode, out.Status = parsed.Data.PaymentID, parsed.Data.PaymentLinkURL, parsed.Data.PaymentCode, parsed.Data.Status
		if parsed.Data.NetAmount != 0 {
			out.NetAmount = parsed.Data.NetAmount
		}
	} else {
		out.PaymentID, out.PaymentLinkURL, out.PaymentCode, out.Status = parsed.PaymentID, parsed.PaymentLinkURL, parsed.PaymentCode, parsed.Status
		if parsed.NetAmount != 0 {
			out.NetAmount = parsed.NetAmount
		}
	}
	if out.Status == "" {
		out.Status = "PENDING"
	}
	return out, nil
}

func (p *SumopodProvider) GetPaymentStatus(ctx context.Context, providerRef string) (string, error) {
	// No verified Sumopod GET-payment endpoint in the public docs consulted;
	// do not invent one. Status is learned from webhooks.
	return "", fmt.Errorf("sumopod GetPaymentStatus: no verified endpoint in docs; use webhook events")
}
func (p *SumopodProvider) CancelPayment(ctx context.Context, providerRef string) error {
	return fmt.Errorf("sumopod CancelPayment: no verified endpoint in docs")
}

// VerifyWebhook verifies Svix-style signatures when SUMOPOD_WEBHOOK_SECRET
// (whsec_...) is set, or a static token when SUMOPOD_WEBHOOK_TOKEN is set.
// Svix: signature = base64(HMAC-SHA256(base64decoded(secret), svix-id + "." + svix-timestamp + "." + body))
// Header svix-signature may contain "v1,<sig>" (possibly multiple, comma/space separated).
func (p *SumopodProvider) VerifyWebhook(secretOrToken string, headers http.Header, body []byte) (bool, error) {
	// Static token path
	if tok := headers.Get("X-Webhook-Token"); tok != "" {
		return hmac.Equal([]byte(tok), []byte(secretOrToken)), nil
	}
	id := headers.Get("Svix-Id")
	ts := headers.Get("Svix-Timestamp")
	sigHeader := headers.Get("Svix-Signature")
	if id == "" || ts == "" || sigHeader == "" {
		return false, fmt.Errorf("missing svix headers")
	}
	secret := strings.TrimPrefix(secretOrToken, "whsec_")
	key, err := base64.StdEncoding.DecodeString(secret)
	if err != nil {
		// secret may already be raw
		key = []byte(secretOrToken)
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(id + "." + ts + "." + string(body)))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	for _, part := range strings.FieldsFunc(sigHeader, func(r rune) bool { return r == ',' || r == ' ' }) {
		sig := strings.TrimPrefix(strings.TrimSpace(part), "v1,")
		sig = strings.TrimPrefix(sig, "v1=")
		if sig == "" {
			continue
		}
		if hmac.Equal([]byte(sig), []byte(expected)) {
			return true, nil
		}
		// also accept hex-encoded signatures
		if decoded, err := hex.DecodeString(sig); err == nil {
			if hmac.Equal(decoded, mac.Sum(nil)) {
				return true, nil
			}
		}
	}
	return false, nil
}

// ---------- Mock Provider (default when SUMOPOD_API_KEY is empty) ----------
// Explicitly a DEVELOPMENT mock. It never pretends to be a real payment.
type MockProvider struct{}

func (MockProvider) Name() string { return "mock" }
func (MockProvider) CreatePayment(ctx context.Context, req CreatePaymentRequest) (*CreatePaymentResponse, error) {
	return &CreatePaymentResponse{
		PaymentID: "mock_" + req.OrderID, PaymentLinkURL: "",
		PaymentCode: "MOCK-QRIS-" + req.OrderID,
		NetAmount:   req.Amount, Status: "PENDING",
	}, nil
}
func (MockProvider) GetPaymentStatus(ctx context.Context, providerRef string) (string, error) {
	return "PENDING", nil
}
func (MockProvider) VerifyWebhook(secretOrToken string, headers http.Header, body []byte) (bool, error) {
	return true, nil
}
func (MockProvider) CancelPayment(ctx context.Context, providerRef string) error { return nil }

func New(cfg *config.Config) PaymentProvider {
	if cfg.UseSumopod() {
		return NewSumopod(cfg)
	}
	return MockProvider{}
}

// WebhookPayload is the documented Sumopod webhook shape.
type WebhookPayload struct {
	EventID   string `json:"event_id"`
	Type      string `json:"type"` // payment.completed | payment.failed | payment.expired
	PaymentID string `json:"payment_id"`
	OrderID   string `json:"order_id"`
	Amount    int64  `json:"amount"`
	Fee       int64  `json:"fee"`
	NetAmount int64  `json:"net_amount"`
	Status    string `json:"status"`
	PaidAt    string `json:"paid_at"`
}
