package notifyservice

import (
	"doublestar/financial/infra"
	financialport "doublestar/financial/internal/financial/core/port"
)

type Service struct {
	idGen    infra.IDGen
	notifier financialport.Notifier
}

func New(idGen infra.IDGen, notifier financialport.Notifier) *Service {
	return &Service{idGen: idGen, notifier: notifier}
}
