package user

import "user-management/domain"

func getUsers(repo Repository) ([]domain.User, error) {
	return repo.GetAll()
}