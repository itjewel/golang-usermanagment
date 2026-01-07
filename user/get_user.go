package user

import "user-management/domain"

func getUser(repo Repository, id uint) (*domain.User, error) {
	return repo.GetByID(id)
}