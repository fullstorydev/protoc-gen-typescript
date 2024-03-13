module github.com/fullstorydev/protoc-gen-typescript/examples/httpchat

go 1.16

require (
	github.com/fullstorydev/grpchan v1.1.2-0.20220223040110-9b5ad76b6f3d
	github.com/fullstorydev/protoc-gen-typescript v0.0.0
	google.golang.org/grpc v1.40.0
	google.golang.org/protobuf v1.33.0
)

replace github.com/fullstorydev/protoc-gen-typescript v0.0.0 => ../..
