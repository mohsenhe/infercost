.PHONY: all proto build-agent build-backend test clean

all: build-agent build-backend

proto:
	@echo "Generating protobuf code..."
	protoc --go_out=. --go-grpc_out=. proto/telemetry/v1/*.proto

build-agent:
	cd agent && go build -o ../bin/kubecostai-agent ./cmd/agent

build-backend:
	cd backend && go build -o ../bin/kubecostai-server ./cmd/server

test:
	cd agent && go test ./...
	cd backend && go test ./...

clean:
	rm -rf bin/ dist/
