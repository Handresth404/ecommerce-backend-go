package services

import (
	"errors"

	"ecommerce-backend-go/internal/dtos"
	"ecommerce-backend-go/internal/models"
	"ecommerce-backend-go/internal/repositories"
	"ecommerce-backend-go/pkg/utils"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService() *UserService {
	return &UserService{repo: repositories.NewUserRepository()}
}

func (s *UserService) Register(dto dtos.RegisterUserDTO) (*models.User, error) {
	// Check if user exists
	existingUser, _ := s.repo.FindByEmail(dto.Email)
	if existingUser != nil {
		return nil, errors.New("email already in use")
	}

	hashedPassword, err := utils.HashPassword(dto.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Name:     dto.Name,
		Email:    dto.Email,
		Password: hashedPassword,
	}

	err = s.repo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) Login(dto dtos.LoginUserDTO) (string, error) {
	user, err := s.repo.FindByEmail(dto.Email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !utils.CheckPasswordHash(dto.Password, user.Password) {
		return "", errors.New("invalid credentials")
	}

	token, err := utils.GenerateJWT(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *UserService) GetUser(id uint) (*models.User, error) {
	return s.repo.FindByID(id)
}

func (s *UserService) UpdateUser(id uint, dto dtos.UpdateUserDTO) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if dto.Name != "" {
		user.Name = dto.Name
	}
	if dto.Email != "" {
		// check if new email exists
		existingUser, _ := s.repo.FindByEmail(dto.Email)
		if existingUser != nil && existingUser.ID != user.ID {
			return nil, errors.New("email already in use")
		}
		user.Email = dto.Email
	}
	if dto.Password != "" {
		hashedPassword, err := utils.HashPassword(dto.Password)
		if err != nil {
			return nil, err
		}
		user.Password = hashedPassword
	}

	err = s.repo.Update(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserService) DeleteUser(id uint) error {
	// check if exists
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	return s.repo.Delete(id)
}
