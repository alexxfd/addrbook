FROM golang:1.22-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service

FROM alpine:3
COPY --from=builder /tmp/service/bin/authenticator /bin/authenticator
ENTRYPOINT ["/bin/authenticator"]
