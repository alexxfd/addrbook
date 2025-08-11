FROM golang:1.24-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/scylladb_migrator

FROM alpine:3
COPY --from=builder /tmp/service/bin/scylladb_migrator /bin/scylladb_migrator
ENTRYPOINT ["/bin/scylladb_migrator"]
