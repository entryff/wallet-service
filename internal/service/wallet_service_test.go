package service

import (
	"context"
	"errors"
	"homework/internal/model"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// фейковый репозиторий
type fakeRepo struct {
	mu      sync.Mutex
	balance int64
}

func (f *fakeRepo) UpdateBalance(ctx context.Context, id uuid.UUID, delta int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.balance+delta < 0 {
		return errors.New("insufficient funds")
	}
	f.balance += delta
	return nil
}

func TestDeposit(t *testing.T) {
	repo := &fakeRepo{balance: 100}
	svc := &WalletService{repo: repo}

	err := svc.Process(context.Background(), model.OperationRequest{
		WalletID:      uuid.New(),
		OperationType: "DEPOSIT",
		Amount:        50,
	})

	require.NoError(t, err)
	require.Equal(t, int64(150), repo.balance)
}

func TestWithdraw(t *testing.T) {
	repo := &fakeRepo{balance: 100}
	svc := NewWalletService(repo)

	err := svc.Process(context.Background(), model.OperationRequest{
		WalletID:      uuid.New(),
		OperationType: "WITHDRAW",
		Amount:        30,
	})

	require.NoError(t, err)
	require.Equal(t, int64(70), repo.balance)
}

func TestConcurrentWithdraw(t *testing.T) {
	repo := &fakeRepo{balance: 1000}
	svc := &WalletService{repo: repo}

	wg := sync.WaitGroup{}
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = svc.Process(context.Background(), model.OperationRequest{
				WalletID:      uuid.New(),
				OperationType: "WITHDRAW",
				Amount:        1,
			})
		}()
	}
	wg.Wait()

	require.Equal(t, int64(0), repo.balance)
}
