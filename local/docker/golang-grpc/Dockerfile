FROM golang:1.22

ARG PROTOC_VERSION=v1.36.4
ARG PROTOC_GRPC_VERSION=v1.5.1

RUN apt-get update && apt install -y protobuf-compiler
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@$PROTOC_VERSION
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$PROTOC_GRPC_VERSION
