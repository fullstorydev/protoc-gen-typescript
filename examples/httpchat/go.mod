module github.com/fullstorydev/protoc-gen-typescript/examples/httpchat

go 1.13

require (
	github.com/fullstorydev/protoc-gen-typescript/plugin v0.0.0-20220113211625-3ffc9f66df98 // indirect
	github.com/jhump/goprotoc v0.4.0 // indirect
	golang.org/x/text v0.3.2 // indirect
	google.golang.org/grpc v1.40.0
	google.golang.org/protobuf v1.27.1
)

replace github.com/fullstorydev/protoc-gen-typescript/plugin v0.0.0-20220113211625-3ffc9f66df98 => ../../plugin
