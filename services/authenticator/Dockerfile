FROM golang:1.24-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service

FROM test-service-goose:local

COPY --from=builder /tmp/service/bin/authenticator /bin/authenticator
COPY --from=builder /tmp/service/run_with_migrations.sh /bin/run.sh
COPY --from=builder /tmp/service/migrations/postgresql/changelog /etc/migrations/postgresql

ENV POSTGRES_CONNECTION_STRING=""
ENV MIGRATIONS_DIR="/etc/migrations/postgresql"

ENTRYPOINT ["/bin/run.sh", "/bin/authenticator"]