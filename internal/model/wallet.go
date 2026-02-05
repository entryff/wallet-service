package model

import "github.com/google/uuid"

type Wallet struct {
	ID      uuid.UUID
	Balance int64
}

type OperationRequest struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}
