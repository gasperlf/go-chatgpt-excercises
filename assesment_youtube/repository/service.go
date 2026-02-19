package main

import (
	"example.com/lewisfr/repository/mailer"
	"example.com/lewisfr/repository/storage"
)

type UserService struct {
	storage storage.Storage
	mailer  mailer.Client
}

func NewUserService(storage storage.Storage, mailer mailer.Client) *UserService {
	return &UserService{
		storage: storage,
		mailer:  mailer,
	}
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (s *UserService) Create(req *CreateUserRequest) error {
	//Create a new user in the database
	user := &storage.User{
		Name:  req.Name,
		Email: req.Email,
	}
	err := s.storage.CreateUser(user)
	if err != nil {
		return err
	}

	//Send welcome email
	err = s.mailer.Send(mailer.UserWelcomeTemplate, user.Name, user.Email, user, false)
	if err != nil {
		return err
	}
	return nil
}
