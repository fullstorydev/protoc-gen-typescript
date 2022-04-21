all: $(GOPATH)/bin/httpchat

%.pb.go %_grpc.pb.go: %.proto
	cd ../../plugin/ && go install ./...
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.26
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.1
	protoc \
		--go_out=. \
		--go_opt=paths=source_relative \
		--go-grpc_out=. \
		--go-grpc_opt=paths=source_relative \
		--typescript_out=./internal/app/src \
		$<

$(GOPATH)/bin/httpchat: httpchat.pb.go httpchat_grpc.pb.go internal/app/build/index.html $(shell find . -name "*.go" -type f)
	go install ./cmd/httpchat

internal/app/build/index.html: $(shell find internal/app/src -type f) $(shell find internal/app/public -type f)
	cd internal/app && npm run build

clean:
	rm -rf internal/app/build
	rm -rf *.pb.go
