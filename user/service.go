package user

import "golang.org/x/crypto/bcrypt"

type Service interface {
	RegisterUser(input RegisterUserInput) (User, error) // mewakilkan kata kerja dari real aktifitas user
}

type service struct {
	repository Repository
}

func NewService(repository Repository) *service {
	return &service{repository}
}

func (s *service) RegisterUser(input RegisterUserInput) (User, error) {
	// mapping data param input RegisterUserInput ke struct User untuk di passing ke service repository User
	user := User{}
	user.Name = input.Name
	user.Email = input.Email
	user.Occupation = input.Occupation
	// hash password untuk disimpan ke db tidak plain string
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.MinCost) // return array of bit and error
	if err != nil {
		return user, err
	}

	user.PasswordHash = string(passwordHash)
	user.Role = "user" // harcoded default user

	newUser, err := s.repository.Save(user) // call service repository save dan passing struct user sesuai contract repository

	if err != nil {
		return newUser, err
	}

	return newUser, nil
}
