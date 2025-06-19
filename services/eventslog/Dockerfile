FROM golang:1.24-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service
# TODO addrbook: добавить сборку мигратора

FROM alpine:3
COPY --from=builder /tmp/service/bin/eventslog /bin/eventslog
ENTRYPOINT ["/bin/eventslog"]
