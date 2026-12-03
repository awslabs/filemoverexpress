# Pin the base image to a fixed release for reproducible builds. For a fully
# immutable pin, replace the tag with a digest (alpine:3.24@sha256:<digest>).
# alpine:3.24 ships Go 1.26, which the pinned tools below require. Alpine sets
# GOTOOLCHAIN=local, so Go will not fetch a newer toolchain on its own.
FROM alpine:3.24 AS builder

ENV GOBIN="/usr/local/bin"
ENV GOPROXY="direct"

# Install required packages
RUN apk add --no-cache nodejs npm go make python3 git
# Pin the Go build tools to exact versions so a changed upstream does not flow straight in.
RUN go install github.com/bufbuild/buf/cmd/buf@v1.75.0
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
RUN go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.1
RUN npm install -g @connectrpc/protoc-gen-connect-es @bufbuild/protoc-gen-es @angular/cli typescript

#################################

# FROM alpine:latest AS output

