package service

import (
	"cmd/internal/domain"
)

type WalletService struct{
	repo domain.WalletRepository
}

func NewWalletService (r domain.WalletRepository) *WalletService{
	return &WalletService{repo: r}
}

func (s *WalletService) Transfer (fromID, toID string, amount float64) error{
	fromWallet, err := s.repo.GetByID(fromID)
	if err != nil{
		return err
	}

	toWallet, err := s.repo.GetByID(toID)
	if err != nil {
		return err
	}

	if fromWallet.Balance < amount{
		return domain.ErrInsufficienFunds
	}

	fromWallet.Balance -= amount
	toWallet.Balance += amount

	s.repo.Update(fromWallet)
	s.repo.Update(toWallet)

	return nil
}