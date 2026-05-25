package domain

import "errors"

var (
	ErrAccountNotFound          = errors.New("account not found")
	ErrDuplicateAccount         = errors.New("account already exists")
	ErrInsufficientFunds        = errors.New("insufficient balance")
	ErrSelfTransfer             = errors.New("cannot transfer to self")
	ErrInvalidAmount            = errors.New("amount must be positive")
	ErrOptimisticLock           = errors.New("concurrent modification detected")
	ErrTransactionNotFound      = errors.New("transaction not found")
	ErrTransactionAlreadyExists = errors.New("transaction already exists")
)
