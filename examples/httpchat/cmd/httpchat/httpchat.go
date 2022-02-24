package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/fullstorydev/grpchan/httpgrpc"
	_ "github.com/fullstorydev/protoc-gen-typescript"
	"github.com/fullstorydev/protoc-gen-typescript/examples/httpchat"
	"google.golang.org/grpc"
)

const (
	httpAddr = "127.0.0.1:9000"
	grpcAddr = "127.0.0.1:9001"
)

func main() {
	flag.Parse()

	svc := &Server{}
	httpGrpcServer := httpgrpc.NewServer(httpgrpc.WithBasePath("/grpc/"))
	httpchat.RegisterChatServer(httpGrpcServer, svc)

	hl, err := net.Listen("tcp", httpAddr)
	if err != nil {
		log.Fatalf("failed it listen on socket %s: %v", httpAddr, err)
	}
	log.Printf("HTTP listening on %s", httpAddr)
	httpServer := http.Server{Handler: httpGrpcServer}
	go httpServer.Serve(hl)
	defer httpServer.Close()

	grpcServer := grpc.NewServer()
	httpchat.RegisterChatServer(grpcServer, svc)

	gl, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed it listen on socket %s: %v", grpcAddr, err)
	}
	log.Printf("gRPC listening on %s", grpcAddr)
	go grpcServer.Serve(gl)
	defer grpcServer.Stop()

	_, err = svc.Send(context.Background(), &httpchat.SendRequest{
		Who:  "server",
		What: "welcome",
	})
	if err != nil {
		log.Fatal(err)
	}
	<-context.Background().Done()
}
