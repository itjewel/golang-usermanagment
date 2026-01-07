package user

import "user-management/domain"

type Repository interface {
	Create(user *domain.User) error
	GetByID(id uint) (*domain.User, error)
	GetByEmail(email string) (*domain.User, error)
	GetAll() ([]domain.User, error)
	Update(user *domain.User) error
	Delete(id uint) error
}

type Service interface {
	CreateUser(user *domain.User) error
	GetUser(id uint) (*domain.User, error)
	GetUsers() ([]domain.User, error)
	UpdateUser(user *domain.User) error
	DeleteUser(id uint) error
	Login(req *domain.LoginRequest) (*domain.LoginResponse, error)
}