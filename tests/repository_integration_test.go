package tests

import (
	"context"
	"homework/internal/repository"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestPostgresConcurrency(t *testing.T) {
	ctx := context.Background()

	db, err := pgxpool.New(ctx,
		"postgres://wallet:wallet@localhost:5432/wallet?sslmode=disable",
	)
	require.NoError(t, err)

	repo := repository.NewWalletRepo(db)

	id := uuid.New()
	_, err = db.Exec(ctx,
		"INSERT INTO wallets(id, balance) VALUES ($1,$2)",
		id, 1000,
	)
	require.NoError(t, err)

	wg := sync.WaitGroup{}
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = repo.UpdateBalance(ctx, id, -1)
		}()
	}
	wg.Wait()

	balance, err := repo.GetBalance(ctx, id)
	require.NoError(t, err)
	require.Equal(t, int64(0), balance)
}
