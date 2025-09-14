package domain

import "time"

type User struct {
	Id       int       `json:"id"`
	Email    string    `json:"email"`
	Name     string    `json:"name"`
	Password string    `json:"-"`
	CreateAt time.Time `json:"created_at"`
	UpdateAt time.Time `json:"updated_at"`
}

type UserRepository interface {
	Create(user *User) error
	GetById(id int) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id int) error
}

type UserService interface {
	CreateUser(email, name, password string) (*User, error)
	GetUser(id int) (*User, error)
	UpdateUser(id int, name string) (*User, error)
	DeleteUser(id int) error
	AuthenticateUser(email, password string) (*User, error)
}
