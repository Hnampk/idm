package grpchandler

import (
	"context"

	"github.com/Hnampk/idm/protos/gen/go/idm/v1"
)

type Handler struct {
	idm.UnimplementedAccountServiceServer
	idm.UnimplementedDownloadTaskServiceServer
}

func NewHandler() *Handler {
	return &Handler{}
}

/*
 */
func (h *Handler) CreateAccount(context.Context, *idm.CreateAccountRequest) (*idm.CreateAccountResponse, error) {
	return &idm.CreateAccountResponse{}, nil
}

func (h *Handler) Login(context.Context, *idm.LoginRequest) (*idm.LoginResponse, error) {
	return &idm.LoginResponse{}, nil
}

func (h *Handler) CreateDownloadTask(context.Context, *idm.CreateDownloadTaskRequest) (*idm.CreateDownloadTaskResponse, error) {
	return &idm.CreateDownloadTaskResponse{}, nil
}

func (h *Handler) GetDownloadTaskList(context.Context, *idm.GetDownloadTaskListRequest) (*idm.GetDownloadTaskListResponse, error) {
	return &idm.GetDownloadTaskListResponse{}, nil
}

func (h *Handler) GetDownloadTaskFile(context.Context, *idm.GetDownloadTaskFileRequest) (*idm.GetDownloadTaskFileResponse, error) {
	return &idm.GetDownloadTaskFileResponse{}, nil
}
