FROM golang:1.21-alpine AS builder

ENV GOPATH=/go

# Установит гуся в $GOPATH/bin
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.24.0

FROM alpine:3
COPY --from=builder /go/bin/goose /bin/goose
