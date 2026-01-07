package user

import (
	"errors"
	"user-management/domain"
	"user-management/util"
)

func login(repo Repository, req *domain.LoginRequest) (*domain.LoginResponse, error) {
	user, err := repo.GetByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	if !util.CheckPassword(req.Password, user.Password) {
		return nil, errors.New("invalid credentials")
	}

	token, err := util.GenerateJWT(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		Token: token,
		User:  *user,
	}, nil
}