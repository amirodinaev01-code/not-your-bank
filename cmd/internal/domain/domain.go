package domain

import(
	"errors"
)

type Wallet struct {
	ID      string
	Balance float64
	Owner   string
}

type WalletRepository interface{
	GetByID (id string) (*Wallet, error)
	Update (wallet *Wallet) error 
}

var (
	ErrAccountNotFound = errors.New("account not found")
 	ErrInsufficienFunds = errors.New("insufficient funds")
)