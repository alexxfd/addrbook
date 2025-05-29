.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/image/goose
build/image/goose:
	docker build ./local/docker/goose-migrator -f ./local/docker/goose-migrator/Dockerfile -t test-service-goose:local && echo "test-service-goose:local image was built"

.PHONY: build/image/grpc
build/image/grpc:
	docker build ./local/docker/golang-grpc -f ./local/docker/golang-grpc/Dockerfile -t test-service-golang-grpc:local && echo "test-service-golang-grpc:local image was built"

.PHONY: tls_certificates
tls_certificates:
	./tls/make_certs.sh `pwd`/tls

.PHONY: compose/start
compose/start:
# 	./local/ssl/make_certs.sh local/ssl
	docker compose up -d

.PHONY: compose/stop
compose/stop:
	docker compose down

.PHONY: compose/suspend
compose/suspend:
	docker compose stop

.PHONY: compose/resume
compose/resume:
	docker compose start

.PHONY: compose/status
compose/status:
	docker compose ps -a

.PHONY: test_infrastructure/start
test_infrastructure/start:
	docker compose -f ./docker-compose-test.yml up -d

.PHONY: test_infrastructure/stop
test_infrastructure/stop:
	docker compose -f ./docker-compose-test.yml down

.PHONY: test_infrastructure/status
test_infrastructure/status:
	docker compose -f ./docker-compose-test.yml ps -a

# TODO: удалить лишнее, раскомментировать нужное
# .PHONY: test/unit
# test/unit:
# 	go test -v $$(go list ./... | grep -v vendor)

# .PHONY: test/integration
# test/integration:
# 	go clean -testcache
# 	go test -v $$(go list ./... | grep -v vendor) -tags integration

# .PHONY: build/migrate_scylla
# build/migrate_scylla:
# 	mkdir -p ./bin && go build -o ./bin/migrate_scylla -ldflags "-X gitlab.corp.mail.ru/rebus/rebus-history/logging.version=$(SERVICE_GO_VERSION)"  ./src/cmd/migrate_scylla/main.go

# .PHONY: build/image/scylla
# build/image/scylla:
# 	docker build ./local/docker/scylla -t scylla:local --no-cache && echo "scylla:local image was built"

# .PHONY: build/image/minimock
# build/image/minimock:
# 	docker build . -f ./local/docker/minimock/Dockerfile -t minimock:local --no-cache && echo "minimock:local image was built"

# .PHONY: migrations/scylla
# migrations/scylla:
# 	if [ "$(origin CONFIG_FILE_PATH)" = "undefined" ]; then \
# 		echo "config file path must be set in environment variable CONFIG_FILE_PATH"; \
# 		exit 1; \
# 	fi
# 	if [ "$(origin SCYLLADB_MIGRATIONS_DIR)" = "undefined" ]; then \
# 		echo "migration files dir path must be set in environment variable SCYLLADB_MIGRATIONS_DIR"; \
# 		exit 1; \
# 	fi
# 	bin/migrate_scylla -config_path=$(CONFIG_FILE_PATH) -migrations_dir=$(SCYLLADB_MIGRATIONS_DIR)

# .PHONY: local/scylladb_init
# local/scylladb_init:
# 	docker exec scylla bash -c "cqlsh --ssl 10.5.0.4 -f /etc/scylla/migrations/001-init-keyspace-and-roles.cql -u cassandra -p cassandra && \
# 	cqlsh --ssl 10.5.0.4 -e 'DROP ROLE cassandra' -u superuser -p Upyachka123!"

# .PHONY: local/migrations
# local/migrations:
# 	docker exec history-service-scylla migrate_scylla -c /usr/local/etc/history-service-cfg.yaml --ignore-unknown-options

# .PHONY: local/scylla_prepare
# local/scylla_prepare: local/scylladb_init local/migrations

# .PHONY: local/connect
# local/connect:
# 	docker exec -ti scylla cqlsh --ssl 10.5.0.4 -u superuser -p Upyachka123!

# .PHONY: local/mocks
# local/mocks:
# 	mkdir -p src/services/mocks
# 	docker run --rm -v $(PWD):/app -w /app minimock:local minimock -i rebus-history/src/services.* -s "_mock.go" -o "src/services/mocks"

# .PHONY: migrations/gateway
# migrations/gateway: postgres/prepare
# 	docker container run --rm \
# 	--volume `pwd`/migrations/postgresql:/var/migrations \
# 	--network host \
# 	--env POSTGRES_HOST="10.5.0.3" \
# 	--env POSTGRES_USERNAME="user" \
# 	--env POSTGRES_PASSWORD="secret" \
# 	--env POSTGRES_DATABASE="test_service" \
# 	--env POSTGRES_SSL="disable" \
# 	--env MIGRATIONS_DIR="changelog" \
# 	--env GOOSE_ACTION="up" \
# 	--workdir "/var/migrations" \
# 	test-service-goose:local \
# 	./migrate.sh

# .PHONY: postgres/prepare
# postgres/prepare:
# 	docker container exec test-service-postgres psql -U user -c "create database test_service"
