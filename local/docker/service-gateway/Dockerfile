FROM golang:1.21-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/gateway

FROM alpine:3
COPY --from=builder /tmp/service/bin/gateway /bin/gateway
ENTRYPOINT ["/bin/gateway"]
