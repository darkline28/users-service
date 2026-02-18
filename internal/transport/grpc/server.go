package grpc

import (
	"net"

	userpb "github.com/darkline28/project-protos/proto/user"
	"github.com/darkline28/users-service/internal/user"
	"google.golang.org/grpc"
)

func RunGRPC(svc user.Service) error {
	netListener, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}
	grpcSrv := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcSrv, NewHandler(svc))
	return grpcSrv.Serve(netListener)
}
