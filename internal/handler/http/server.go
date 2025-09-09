package httphandler

import (
	"context"
	"net/http"

	grpchandler "github.com/Hnampk/idm/internal/handler/grpc"
	"github.com/Hnampk/idm/protos/gen/go/idm/v1"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

type Server interface {
	Start(ctx context.Context) error
}

type server struct {
}

func NewServer() Server {
	return &server{}
}

func (s *server) Start(ctx context.Context) error {
	mux := runtime.NewServeMux()
	handler := grpchandler.NewHandler()

	if err := idm.RegisterAccountServiceHandlerServer(ctx, mux, handler); err != nil {
		return err
	}
	if err := idm.RegisterDownloadTaskServiceHandlerServer(ctx, mux, handler); err != nil {
		return err
	}

	return http.ListenAndServe(":8080", mux)
}
