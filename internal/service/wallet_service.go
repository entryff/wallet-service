package service

import (
	"context"

	"github.com/google/uuid"
	"homework/internal/model"
)

// интерфейс вместо конкретного типа
type walletRepo interface {
	UpdateBalance(ctx context.Context, id uuid.UUID, delta int64) error
}

type WalletService struct {
	repo walletRepo
}

func NewWalletService(r walletRepo) *WalletService {
	return &WalletService{repo: r}
}

func (s *WalletService) Process(ctx context.Context, req model.OperationRequest) error {
	amount := req.Amount
	if req.OperationType == "WITHDRAW" {
		amount = -amount
	}
	return s.repo.UpdateBalance(ctx, req.WalletID, amount)
}
