FROM golang:1.24-alpine AS builder

RUN apk add make
ADD . /tmp/service
RUN cd /tmp/service && make build/service

FROM test-service-scylladb-migrator:local AS migrator

FROM alpine:3
COPY --from=migrator /bin/scylladb_migrator /bin/scylladb_migrator
COPY --from=builder /tmp/service/bin/eventslog /bin/eventslog
COPY --from=builder /tmp/service/run_with_migrations.sh /bin/run.sh
COPY --from=builder /tmp/service/migrations/scylladb/changelog /etc/migrations/scylladb
RUN chmod +x /bin/run.sh

ENV SCYLLADB_MIGRATIONS_ENABLED="1"
ENV MIGRATIONS_DIR="/etc/migrations/scylladb"
ENV CONFIG_FILE_PATH=""
ENV LOG_LEVEL="debug"
ENV SCYLLADB_MIGRATION_USERNAME=""
ENV SCYLLADB_MIGRATION_PASSWORD=""

ENTRYPOINT ["/bin/run.sh"]