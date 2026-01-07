package user

import "user-management/domain"

func updateUser(repo Repository, user *domain.User) error {
	return repo.Update(user)
}