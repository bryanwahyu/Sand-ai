package mysql

import (
    "database/sql"
    dom "socialgame/internal/domain/user"
)

type UserRepo struct{ db *sql.DB }

func NewUserRepo(db *sql.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) GetByEmail(email string) (*dom.User, error) {
    row := r.db.QueryRow("SELECT id, email, username, password_hash, created_at FROM users WHERE email=?", email)
    var u dom.User
    if err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt); err != nil {
        return nil, err
    }
    return &u, nil
}

func (r *UserRepo) GetByID(id dom.ID) (*dom.User, error) {
    row := r.db.QueryRow("SELECT id, email, username, password_hash, created_at FROM users WHERE id=?", id)
    var u dom.User
    if err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.CreatedAt); err != nil {
        return nil, err
    }
    return &u, nil
}

func (r *UserRepo) Create(u *dom.User) error {
    res, err := r.db.Exec("INSERT INTO users(email, username, password_hash) VALUES(?,?,?)", u.Email, u.Username, u.PasswordHash)
    if err != nil {
        return err
    }
    id, _ := res.LastInsertId()
    u.ID = dom.ID(id)
    return nil
}

