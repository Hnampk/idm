package grpchandler

import (
	"context"
	"net"

	"github.com/Hnampk/idm/protos/gen/go/idm/v1"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/validator"
	"google.golang.org/grpc"
)

type Server interface {
	Start(ctx context.Context) error
}

type server struct {
	accountHandler  idm.AccountServiceServer
	downloadHandler idm.DownloadTaskServiceServer
}

func NewServer(
	accountHandler idm.AccountServiceServer,
	downloadHandler idm.DownloadTaskServiceServer,
) Server {
	return &server{
		accountHandler:  accountHandler,
		downloadHandler: downloadHandler,
	}
}

func (s *server) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", "localhost:8080")
	if err != nil {
		return err
	}

	defer listener.Close()

	server := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			validator.UnaryServerInterceptor(),
		),
		grpc.ChainStreamInterceptor(
			validator.StreamServerInterceptor(),
		),
	)
	idm.RegisterAccountServiceServer(server, s.accountHandler)
	idm.RegisterDownloadTaskServiceServer(server, s.downloadHandler)
	return server.Serve(listener)
}
