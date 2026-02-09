# Makefile for generating Protobuf code using Buf

# Directory for binaries
BIN_DIR := ./bin

# Add bin to PATH
export PATH := $(BIN_DIR):$(PATH)

# Default goal
.PHONY: all
all: install-tools generate

# Install required tools into bin directory
.PHONY: install-tools
install-tools:
	@mkdir -p $(BIN_DIR)
	@GOBIN=$(CURDIR)/bin go install github.com/bufbuild/buf/cmd/buf@latest
	@GOBIN=$(CURDIR)/bin go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	@GOBIN=$(CURDIR)/bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@GOBIN=$(CURDIR)/bin go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	@GOBIN=$(CURDIR)/bin go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest

# Update buf module dependencies
.PHONY: buf-update
buf-update:
	./bin/buf dep update

# Generate code from Protobuf definitions in api folder
.PHONY: generate
generate:
	rm -rf gen/swagger
	buf generate --template buf.gen.yaml