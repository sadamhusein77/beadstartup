package user

import (
	"errors"
	"fmt"
	"log/slog"

	"golang.org/x/crypto/bcrypt"
)

// ErrInvalidCredentials is the only login error exposed to callers.
// It intentionally does not reveal whether the email exists.
var ErrInvalidCredentials = errors.New("invalid email or password")

// dummyHash keeps the not-found path as expensive as the wrong-password
// path, so response timing does not reveal whether an email is registered.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.MinCost)

type Service interface {
	RegisterUser(input RegisterUserInput) (User, error) // mewakilkan kata kerja dari real aktifitas user
	Login(input LoginInput) (User, error)
	IsEmailAvailability(input CheckEmailInput) (bool, error)
	SaveAvatar(ID int, fileLocation string) (User, error)
	GetUserById(ID int) (User, error)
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

func (s *service) Login(input LoginInput) (User, error) {
	email := input.Email
	password := input.Password

	user, err := s.repository.FindByEmail(email) // check ke db dengan param email yg diinput user
	if err != nil {
		// Internal failure (e.g. DB down): log the real cause server-side,
		// never expose it to the client.
		slog.Error("login: find user by email failed", "email", email, "error", err)
		return user, fmt.Errorf("login: %w", err)
	}

	if user.ID == 0 {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		slog.Warn("login failed: user not found", "email", email)
		return user, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		slog.Warn("login failed: password mismatch", "user_id", user.ID, "email", email)
		return user, ErrInvalidCredentials
	}

	return user, nil
}

func (s service) IsEmailAvailability(input CheckEmailInput) (bool, error) {
	email := input.Email

	user, err := s.repository.FindByEmail(email) // check ke db dengan param email yg diinput user
	if err != nil {
		slog.Error("check email availability failed", "error", err)
		return false, fmt.Errorf("check email availability: %w", err)
	}

	if user.ID == 0 { // email belum pernah terregister
		return true, nil
	}

	return false, nil
}

func (s service) SaveAvatar(ID int, fileLocation string) (User, error) {
	user, err := s.repository.FindById(ID) // check user by id

	if err != nil {
		return user, err
	}

	user.AvatarFileName = fileLocation
	updatedUser, err := s.repository.Update(user) // jika idnya ada update datanya avatar filenamenya

	if err != nil { // return error jika ada error saat update
		return updatedUser, err
	}

	return updatedUser, nil // return user updated
}

func (s service) GetUserById(ID int) (User, error) {
	user, err := s.repository.FindById(ID)
	if err != nil {
		return user, err
	}

	if user.ID == 0 {
		return user, errors.New("User not found")
	}

	return user, nil
}
