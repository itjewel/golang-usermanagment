package user

import "user-management/domain"

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateUser(user *domain.User) error {
	return createUser(s.repo, user)
}

func (s *service) GetUser(id uint) (*domain.User, error) {
	return getUser(s.repo, id)
}

func (s *service) GetUsers() ([]domain.User, error) {
	return getUsers(s.repo)
}

func (s *service) UpdateUser(user *domain.User) error {
	return updateUser(s.repo, user)
}

func (s *service) DeleteUser(id uint) error {
	return deleteUser(s.repo, id)
}

func (s *service) Login(req *domain.LoginRequest) (*domain.LoginResponse, error) {
	return login(s.repo, req)
}