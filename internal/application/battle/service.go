package battle

import (
    dom "socialgame/internal/domain/battle"
)

type Service struct {
    mgr dom.Manager
}

func NewService(mgr dom.Manager) *Service { return &Service{mgr: mgr} }

func (s *Service) Start(a, b dom.GroupRef) (dom.ID, error) {
    return s.mgr.Start(a, b)
}

func (s *Service) Submit(id dom.ID, act dom.Action) error { return s.mgr.Submit(id, act) }

func (s *Service) State(id dom.ID) (*dom.State, error) { return s.mgr.State(id) }

