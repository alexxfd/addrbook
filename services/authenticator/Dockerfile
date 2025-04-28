FROM golang:1.22-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service

FROM alpine:3

COPY --from=builder /tmp/service/bin/authenticator /bin/authenticator
COPY /tmp/service/run_with_migrations.sh /bin/run.sh
COPY /tmp/service/migrations/postgresql /etc/migrations/postgresql

ENV POSTGRES_CONNECTION_STRING
ENV MIGRATIONS_DIR_PATH="/etc/migrations/postgresql"

ENTRYPOINT ["/bin/run.sh"]
