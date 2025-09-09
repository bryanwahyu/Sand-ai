package mysql

import (
    "database/sql"
    dom "socialgame/internal/domain/group"
)

type GroupRepo struct{ db *sql.DB }

func NewGroupRepo(db *sql.DB) *GroupRepo { return &GroupRepo{db: db} }

func (r *GroupRepo) Create(g *dom.Group) error {
    res, err := r.db.Exec("INSERT INTO groups(name, owner_id) VALUES(?,?)", g.Name, g.OwnerID)
    if err != nil {
        return err
    }
    id, _ := res.LastInsertId()
    g.ID = dom.ID(id)
    return nil
}

func (r *GroupRepo) AddMember(groupID dom.ID, userID int64) error {
    _, err := r.db.Exec("INSERT IGNORE INTO group_members(group_id, user_id) VALUES(?,?)", groupID, userID)
    return err
}

func (r *GroupRepo) GetByID(id dom.ID) (*dom.Group, []dom.Member, error) {
    row := r.db.QueryRow("SELECT id, name, owner_id, created_at FROM groups WHERE id=?", id)
    var g dom.Group
    if err := row.Scan(&g.ID, &g.Name, &g.OwnerID, &g.CreatedAt); err != nil {
        return nil, nil, err
    }
    rows, err := r.db.Query("SELECT group_id, user_id, joined_at FROM group_members WHERE group_id=?", id)
    if err != nil {
        return &g, nil, err
    }
    defer rows.Close()
    var ms []dom.Member
    for rows.Next() {
        var m dom.Member
        if err := rows.Scan(&m.GroupID, &m.UserID, &m.Joined); err != nil {
            return &g, nil, err
        }
        ms = append(ms, m)
    }
    return &g, ms, nil
}

