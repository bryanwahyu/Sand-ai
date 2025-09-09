package group

import "time"

type ID int64

type Group struct {
    ID        ID
    Name      string
    OwnerID   int64
    CreatedAt time.Time
}

type Member struct {
    GroupID ID
    UserID  int64
    Joined  time.Time
}

type Repository interface {
    Create(g *Group) error
    AddMember(groupID ID, userID int64) error
    GetByID(id ID) (*Group, []Member, error)
}

