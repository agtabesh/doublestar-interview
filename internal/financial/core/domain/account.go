package domain

type Account struct {
	ID       string
	Balance  int64
	Currency string
	Status   string
	Version  int64
}
