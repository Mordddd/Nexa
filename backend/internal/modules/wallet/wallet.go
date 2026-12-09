package wallet

import (
	"errors"
	"fmt"
	"time"

	"github.com/nexora/backend/internal/models"
	"github.com/nexora/backend/internal/util"
	"gorm.io/gorm"
)

// Service owns the immutable ledger. Every balance change goes through
// Credit/Debit inside a DB transaction, with a ledger row. Balances are
// never overwritten without a corresponding ledger entry.
type Service struct{ DB *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{DB: db} }

func (s *Service) GetWallet(userID string) (*models.Wallet, error) {
	var w models.Wallet
	if err := s.DB.Where("user_id = ?", userID).First(&w).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

func (s *Service) EnsureWallet(tx *gorm.DB, userID string) (*models.Wallet, error) {
	var w models.Wallet
	if err := tx.Where("user_id = ?", userID).First(&w).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			w = models.Wallet{ID: util.NewID(), UserID: userID, Currency: "IDR", Balance: 0}
			if err := tx.Create(&w).Error; err != nil {
				return nil, err
			}
			return &w, nil
		}
		return nil, err
	}
	return &w, nil
}

// CreditAtomic credits amount (>0) exactly once for the given idempotency key.
// If a COMPLETED transaction with the same key already exists, it is returned
// without crediting again (duplicate webhook / retry safe).
func (s *Service) CreditAtomic(userID string, amount int64, typ, description, referenceID, idempotencyKey string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("credit amount must be positive")
	}
	var out *models.Transaction
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.Transaction
		if err := tx.Where("idempotency_key = ?", idempotencyKey).First(&existing).Error; err == nil {
			if existing.Status == "COMPLETED" {
				out = &existing
				return nil
			}
			// Pending transaction for the same key: complete it now.
			w, err := s.EnsureWallet(tx, userID)
			if err != nil {
				return err
			}
			if err := tx.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
				return err
			}
			existing.Status = "COMPLETED"
			if err := tx.Save(&existing).Error; err != nil {
				return err
			}
			out = &existing
			return nil
		}
		w, err := s.EnsureWallet(tx, userID)
		if err != nil {
			return err
		}
		if err := tx.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
			return err
		}
		tr := &models.Transaction{
			ID: util.NewID(), UserID: userID, WalletID: w.ID, Type: typ, Status: "COMPLETED",
			Amount: amount, Currency: "IDR", Description: description,
			ReferenceID: referenceID, IdempotencyKey: idempotencyKey,
			CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := tx.Create(tr).Error; err != nil {
			return err
		}
		out = tr
		return nil
	})
	return out, err
}

// DebitAtomic debits amount (>0) or returns ErrInsufficientBalance.
var ErrInsufficientBalance = errors.New("insufficient balance")

func (s *Service) DebitAtomic(userID string, amount int64, typ, description, referenceID, idempotencyKey string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("debit amount must be positive")
	}
	var out *models.Transaction
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.Transaction
		if err := tx.Where("idempotency_key = ?", idempotencyKey).First(&existing).Error; err == nil {
			if existing.Status == "COMPLETED" {
				out = &existing
				return nil
			}
		}
		w, err := s.EnsureWallet(tx, userID)
		if err != nil {
			return err
		}
		// Re-read balance inside the transaction
		var fresh models.Wallet
		if err := tx.Where("id = ?", w.ID).First(&fresh).Error; err != nil {
			return err
		}
		if fresh.Balance < amount {
			return ErrInsufficientBalance
		}
		if err := tx.Model(&models.Wallet{}).Where("id = ?", w.ID).Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
			return err
		}
		tr := &models.Transaction{
			ID: util.NewID(), UserID: userID, WalletID: w.ID, Type: typ, Status: "COMPLETED",
			Amount: -amount, Currency: "IDR", Description: description,
			ReferenceID: referenceID, IdempotencyKey: idempotencyKey,
			CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := tx.Create(tr).Error; err != nil {
			return err
		}
		out = tr
		return nil
	})
	return out, err
}

// CreatePending creates a PENDING ledger entry (e.g. a top-up awaiting payment).
func (s *Service) CreatePending(userID string, amount int64, typ, description, referenceID, idempotencyKey string) (*models.Transaction, error) {
	w, err := s.GetWallet(userID)
	if err != nil {
		return nil, err
	}
	tr := &models.Transaction{
		ID: util.NewID(), UserID: userID, WalletID: w.ID, Type: typ, Status: "PENDING",
		Amount: amount, Currency: "IDR", Description: description,
		ReferenceID: referenceID, IdempotencyKey: idempotencyKey,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := s.DB.Create(tr).Error; err != nil {
		return nil, err
	}
	return tr, nil
}

func (s *Service) ListTransactions(userID string, page, limit int) ([]models.Transaction, int64, error) {
	var total int64
	_ = s.DB.Model(&models.Transaction{}).Where("user_id = ?", userID).Count(&total).Error
	var rows []models.Transaction
	err := s.DB.Where("user_id = ?", userID).Order("created_at DESC").Offset(util.Offset(page, limit)).Limit(limit).Find(&rows).Error
	return rows, total, err
}

func (s *Service) Totals(userID string) (topups, spending int64) {
	var rows []models.Transaction
	_ = s.DB.Where("user_id = ? AND status = 'COMPLETED'", userID).Find(&rows).Error
	for _, r := range rows {
		if r.Type == "TOPUP" && r.Amount > 0 {
			topups += r.Amount
		}
		if r.Amount < 0 {
			spending += -r.Amount
		}
	}
	return
}
