package user

import (
	"user-management/domain"
	"user-management/util"
)

func createUser(repo Repository, user *domain.User) error {
	hashedPassword, err := util.HashPassword(user.Password)
	if err != nil {
		return err
	}
	user.Password = hashedPassword
	return repo.Create(user)
}