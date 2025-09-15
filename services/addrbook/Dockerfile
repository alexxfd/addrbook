FROM golang:1.24-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service

FROM alpine:3
COPY --from=builder /tmp/service/bin/addressbook /bin/addressbook

ENTRYPOINT ["/bin/addressbook"]