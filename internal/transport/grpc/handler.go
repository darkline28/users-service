package grpc

import (
	"context"

	userpb "github.com/darkline28/project-protos/proto/user"
	"github.com/darkline28/users-service/internal/user"
)

type Handler struct {
	svc user.Service
	userpb.UnimplementedUserServiceServer
}

func NewHandler(svc user.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) CreateUser(ctx context.Context, req *userpb.CreateUserRequest) (*userpb.CreateUserResponse, error) {
	newUser := user.User{
		Email:    req.Email,
		Password: req.Password,
	}

	createdUser, err := h.svc.Create(newUser)
	if err != nil {
		return nil, err
	}

	result := userpb.User{
		Id:    uint32(createdUser.ID),
		Email: createdUser.Email,
	}

	return &userpb.CreateUserResponse{User: &result}, nil

}

func (h *Handler) GetUser(ctx context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	id := req.Id
	domainUser, err := h.svc.GetByID(int(id))
	if err != nil {
		return nil, err
	}
	resultUser := userpb.User{
		Id:    uint32(domainUser.ID),
		Email: domainUser.Email,
	}

	return &userpb.GetUserResponse{User: &resultUser}, nil
}

func (h *Handler) ListUsers(ctx context.Context, req *userpb.ListUsersRequest) (*userpb.ListUsersResponse, error) {
	allUsers, err := h.svc.List()
	if err != nil {
		return nil, err
	}
	var users []*userpb.User

	for _, usr := range allUsers {
		user := &userpb.User{
			Id:    uint32(usr.ID),
			Email: usr.Email,
		}
		users = append(users, user)
	}
	return &userpb.ListUsersResponse{Users: users}, nil
}

func (h *Handler) UpdateUser(ctx context.Context, req *userpb.UpdateUserRequest) (*userpb.UpdateUserResponse, error) {
	updateUser, err := h.svc.Update(int(req.Id), req.Email)
	if err != nil {
		return nil, err
	}
	user := userpb.User{
		Id:    uint32(updateUser.ID),
		Email: updateUser.Email,
	}

	return &userpb.UpdateUserResponse{User: &user}, nil

}

func (h *Handler) DeleteUser(ctx context.Context, req *userpb.DeleteUserRequest) (*userpb.DeleteUserResponse, error) {
	id := req.Id
	err := h.svc.Delete(int(id))
	if err != nil {
		return nil, err
	}
	return &userpb.DeleteUserResponse{}, nil
}
