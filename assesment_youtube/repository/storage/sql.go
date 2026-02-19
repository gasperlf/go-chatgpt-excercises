package storage

import "database/sql"

type SqlStorage struct {
	db *sql.DB
}

func NewSqlStorage(db *sql.DB) *SqlStorage {
	return &SqlStorage{db: db}
}

func (s *SqlStorage) CreateUser(user *User) error {
	query := "INSERT INTO users (name, email) VALUES (?, ?)"
	_, err := s.db.Exec(query, user.Name, user.Email)
	return err
}
