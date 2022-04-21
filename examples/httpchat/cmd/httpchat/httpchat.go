package main

import (
	"context"
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/fullstorydev/grpchan/httpgrpc"
	_ "github.com/fullstorydev/protoc-gen-typescript"
	"google.golang.org/grpc"

	"github.com/fullstorydev/protoc-gen-typescript/examples/httpchat"
	"github.com/fullstorydev/protoc-gen-typescript/examples/httpchat/internal"
)

const (
	httpAddr = "127.0.0.1:9000"
	grpcAddr = "127.0.0.1:9001"
)

func main() {
	flag.Parse()

	svc := &internal.Server{}

	// Setup an HTTP server
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(internal.Assets)))

	// Setup an HTTP+gRPC server mounted at `/grpc`
	httpGrpcServer := httpgrpc.NewServer(httpgrpc.WithBasePath("/grpc/"))
	httpchat.RegisterChatServer(httpGrpcServer, svc)
	mux.Handle("/grpc/", httpGrpcServer)
	httpServer := http.Server{Handler: mux}

	hl, err := net.Listen("tcp", httpAddr)
	if err != nil {
		log.Fatalf("failed it listen on socket %s: %v", httpAddr, err)
	}
	log.Printf("HTTP listening on %s", httpAddr)
	go httpServer.Serve(hl)
	defer httpServer.Close()

	// Setup an gRPC server also.  This is not required to run this sample, but is only
	// here to illustrate how a real service might be setup that supports both
	// service-to-service gRPC and browser-to-service HTTP.
	grpcServer := grpc.NewServer()
	httpchat.RegisterChatServer(grpcServer, svc)

	gl, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("failed it listen on socket %s: %v", grpcAddr, err)
	}
	log.Printf("gRPC listening on %s", grpcAddr)
	go grpcServer.Serve(gl)
	defer grpcServer.Stop()

	// See our chat log with an initial message.
	_, err = svc.Send(context.Background(), &httpchat.SendRequest{
		Who:  "server",
		What: "welcome",
	})
	if err != nil {
		log.Fatal(err)
	}
	<-context.Background().Done()
}
