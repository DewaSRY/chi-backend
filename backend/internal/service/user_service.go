package service

import (
	"github.com/DewaSRY/chi-backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo domain.UserRepository
}

func NewUserService(userRepo domain.UserRepository) domain.UserService {
	return &userService{
		userRepo: userRepo,
	}
}

func (s *userService) GetUser(id int) (*domain.User, error) {
	return s.userRepo.GetById(id)
}

func (s *userService) CreateUser(email, name, password string) (*domain.User, error) {
	existingUser, err := s.userRepo.GetByEmail(email)

	if err != nil && err != domain.ErrUserNotFound {
		return nil, err
	}

	if existingUser != nil {
		return nil, domain.ErrUserAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:    email,
		Name:     name,
		Password: string(hashedPassword),
	}

	err = s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) UpdateUser(id int, name string) (*domain.User, error) {
	user, err := s.userRepo.GetById(id)
	if err != nil {
		return nil, err
	}

	user.Name = name
	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *userService) DeleteUser(id int) error {
	return s.userRepo.Delete(id)
}

func (s *userService) AuthenticateUser(email, password string) (*domain.User, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password), []byte(password),
	); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	return user, nil
}
