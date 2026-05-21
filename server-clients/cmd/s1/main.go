package main

import (
	"context"
	"log"
	"net"

	registerv1 "github.com/Norzuiso/protocol/gen/go/orchestrator/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const ORCHESTRATOR_ENDPOINT = "locahost:50051"
const CLIENT_NUMBER = "2"

const CLIENT_PORT = ":5005" + CLIENT_NUMBER
const CLIENT_ENDPOINT = "localhost" + CLIENT_PORT

func main() {
	conn, err := grpc.NewClient(ORCHESTRATOR_ENDPOINT,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	registerClient := registerv1.NewRegistryServiceClient(conn)
	res, err := registerClient.Register(context.Background(), &registerv1.RegistryRequest{
		Name:     CLIENT_NUMBER,
		Endpoint: CLIENT_ENDPOINT,
		Category: "Client",
	})
	if err != nil {
		log.Fatal("Error registering service")
	}

	log.Println(res.ResponseMessage)

	lis, err := net.Listen("tcp", CLIENT_PORT)
}
