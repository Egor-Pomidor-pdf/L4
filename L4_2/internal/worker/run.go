package worker

import (
	"fmt"
	"net"

	"mygrep/proto"

	"google.golang.org/grpc"
)

func Run(addr string, poolSize int) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterGrepServiceServer(grpcServer, NewServer(poolSize))

	return grpcServer.Serve(lis)
}
