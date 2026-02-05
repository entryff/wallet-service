package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletRepo struct {
	db *pgxpool.Pool
}

func NewWalletRepo(db *pgxpool.Pool) *WalletRepo {
	return &WalletRepo{db: db}
}

func (r *WalletRepo) GetBalance(ctx context.Context, id uuid.UUID) (int64, error) {
	var balance int64
	err := r.db.QueryRow(ctx, `SELECT balance FROM wallets WHERE id=$1`, id).Scan(&balance)
	return balance, err
}

func (r *WalletRepo) UpdateBalance(ctx context.Context, id uuid.UUID, delta int64) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var balance int64
	err = tx.QueryRow(ctx,
		`SELECT balance FROM wallets WHERE id=$1 FOR UPDATE`, id,
	).Scan(&balance)
	if err != nil {
		return err
	}

	if balance+delta < 0 {
		return errors.New("insufficient funds")
	}

	_, err = tx.Exec(ctx,
		`UPDATE wallets SET balance = balance + $1 WHERE id=$2`,
		delta, id,
	)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
