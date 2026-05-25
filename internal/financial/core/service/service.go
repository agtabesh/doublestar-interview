package service

import (
	"doublestar/financial/infra"
	financialport "doublestar/financial/internal/financial/core/port"
)

type Service struct {
	repo     financialport.Repository
	notifier financialport.Notifier
	idGen    infra.IDGen
	logger   infra.Logger
	queue    financialport.Queue
}

func New(repo financialport.Repository, notifier financialport.Notifier, idGen infra.IDGen, logger infra.Logger, queue financialport.Queue) *Service {
	return &Service{repo: repo, notifier: notifier, idGen: idGen, logger: logger, queue: queue}
}
