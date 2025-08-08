package main

import (
	"context"
	"io"
	"log"

	pb "github.com/ezrachai/usm-bus/usmbus-grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main(){
	conn, err := grpc.NewClient("localhost:8080", grpc.WithTransportCredentials(insecure.NewCredentials()))

	if err!= nil {
		log.Fatal("Failed to connect to gRPC server")
	}

	defer conn.Close()

	c:= pb.NewUSMBusClient(conn)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	locationStream, err := c.GetLocations(ctx, &pb.NoParams{})
	if err!= nil {
		log.Fatal("error calling function GetMenu")
	}

	done := make(chan bool)

	go func(){
		for {
			resp, err := locationStream.Recv()
			if err == io.EOF {
				done <- true
				return
			}

			if err != nil {
				log.Fatalf("Cannot receive %v", err)
			}
			log.Printf("Received: %v", resp)
		}
	}()

	<- done
}