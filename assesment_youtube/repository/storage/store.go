package storage

type User struct {
	ID    int
	Name  string
	Email string
}

type Storage interface {
	CreateUser(user *User) error
}
