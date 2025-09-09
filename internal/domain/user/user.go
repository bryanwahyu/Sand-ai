package user

import "time"

type ID int64

type User struct {
    ID           ID
    Email        string
    Username     string
    PasswordHash string
    CreatedAt    time.Time
}

type Repository interface {
    GetByEmail(email string) (*User, error)
    GetByID(id ID) (*User, error)
    Create(u *User) error
}

