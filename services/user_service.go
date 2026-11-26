package services

import (
	"github.com/iamrajatsharma/user-crud-app/models"
	"github.com/iamrajatsharma/user-crud-app/repositories"
	"github.com/iamrajatsharma/user-crud-app/utils"
)

type UserService struct {
	UserRepo *repositories.UserRepository
}

func NewUserService(userRepo *repositories.UserRepository) *UserService {
	return &UserService{
		UserRepo: userRepo,
	}
}

func (user *UserService) GetAllUsers() ([]models.GetUser, error) {
	users, err := user.UserRepo.GetAllUsers()

	if err != nil {
		return nil, err
	}
	return users, nil
}

func (user *UserService) GetUserById(id string) (models.GetUser, error) {
	users, err := user.UserRepo.GetUserById(id)

	if err != nil {
		return models.GetUser{}, err
	}
	return users, nil
}

func (user *UserService) UpdateUser(input models.UpdateUser, id string) (models.GetUser, error) {
	users, err := user.UserRepo.UpdateUser(input, id)

	if err != nil {
		return models.GetUser{}, err
	}
	return users, nil
}

func (user *UserService) DeleteUser(id string) (string, error) {
	msg, err := user.UserRepo.DeleteUser(id)
	if err != nil {
		return "", err
	}
	return msg, nil
}

func (user *UserService) AddUser(input models.UpdateUser) (models.GetUser, error) {

	hashedPassword, err := utils.HashPassword(input.Password)

	if err != nil {
		return models.GetUser{}, err
	}

	input.Password = hashedPassword

	resp, err := user.UserRepo.AddUser(input)
	if err != nil {
		return models.GetUser{}, err
	}
	return resp, nil
}
