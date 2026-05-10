.PHONY: fds sqlc bufgen build test lint

# Regenerate FileDescriptorSet for dynamic gRPC (requires buf).
fds:
	buf build api/proto -o gen/attempt.fds --as-file-descriptor-set
	cp gen/attempt.fds internal/adapters/inbound/grpc/attempt.fds

# Optional: protobuf codegen if remote buf plugins are reachable.
bufgen:
	buf generate

sqlc:
	sqlc generate

build:
	go build -o bin/attempt-service ./cmd/attempt-service

test:
	go test ./...

lint:
	golangci-lint run ./...
