package repository

import (
	"cmd/internal/domain"
	"sync"
)

type MemoryRepository struct {
	mu      sync.RWMutex
	wallets map[string]*domain.Wallet
}

func NewMemoryRepository() *MemoryRepository{
	return &MemoryRepository{
		wallets : make(map[string]*domain.Wallet),
	}
}

func (r *MemoryRepository) GetByID (id string) (*domain.Wallet, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	wallet, ok := r.wallets[id]

	if !ok {
		return nil, domain.ErrAccountNotFound
	}
	return wallet, nil
}

func (r *MemoryRepository) Update (wallet *domain.Wallet) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.wallets[wallet.ID] = wallet
	return nil
}