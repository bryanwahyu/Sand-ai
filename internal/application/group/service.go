package group

import (
    dom "socialgame/internal/domain/group"
)

type Service struct {
    repo dom.Repository
}

func NewService(repo dom.Repository) *Service { return &Service{repo: repo} }

func (s *Service) Create(name string, ownerID int64) (*dom.Group, error) {
    g := &dom.Group{Name: name, OwnerID: ownerID}
    if err := s.repo.Create(g); err != nil {
        return nil, err
    }
    if err := s.repo.AddMember(g.ID, ownerID); err != nil {
        return nil, err
    }
    return g, nil
}

func (s *Service) Join(groupID dom.ID, userID int64) error {
    return s.repo.AddMember(groupID, userID)
}

func (s *Service) Get(groupID dom.ID) (*dom.Group, []dom.Member, error) {
    return s.repo.GetByID(groupID)
}

