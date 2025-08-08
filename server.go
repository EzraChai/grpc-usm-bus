package main

import (
	"net"

	pb "github.com/ezrachai/usm-bus/usmbus-grpc"
)

type server struct {
	pb.UnimplementedUSMBusServer
}

func main() {

	lis, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer lis.Close()

	

}
