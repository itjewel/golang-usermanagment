package handlers

import "user-management/user"

type Handler struct {
	userSvc user.Service
}

func NewHandler(userSvc user.Service) *Handler {
	return &Handler{userSvc: userSvc}
}