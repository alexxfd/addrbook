FROM golang:1.21-alpine

# env-ы также используются мигратором
ENV SCYLLADB_MIGRATIONS_DIR=/var/scylla/data/migrations
ENV CONFIG_FILE_PATH=/usr/local/etc/history-service-cfg.yaml

RUN apk add make gcc libc-dev

ADD . /tmp/service

RUN cd /tmp/service \
	&& make build/service \
	&& make build/migrate_scylla

RUN cd /tmp/service \
	&& cp bin/rebus-history /bin/rebus-history \
	&& cp bin/migrate_scylla /bin/migrate_scylla \
    && mkdir -p $SCYLLADB_MIGRATIONS_DIR \
	&& cp migrations/scylla/* $SCYLLADB_MIGRATIONS_DIR

RUN apk del make && rm -r /tmp/service

ENTRYPOINT /bin/rebus-history -c "$CONFIG_FILE_PATH" --ignore-unknown-options
