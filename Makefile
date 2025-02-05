.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/gateway
build/gateway:
	mkdir -p ./bin && go build -o ./bin/gateway ./src/cmd/gateway/main.go

.PHONY: build/image/gateway
build/image/gateway:
	docker build . -f ./local/docker/service-gateway/Dockerfile -t test-service-gateway:local && echo "test-service-gateway:local image was built"

.PHONY: build/image/goose
build/image/goose:
	docker build ./local/docker/goose-migrator -f ./local/docker/goose-migrator/Dockerfile -t test-service-goose:local && echo "test-service-goose:local image was built"

.PHONY: build/image/grpc
build/image/grpc:
	docker build ./local/docker/golang-grpc -f ./local/docker/golang-grpc/Dockerfile -t test-service-golang-grpc:local && echo "test-service-golang-grpc:local image was built"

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

.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/integration
test/integration:
	go clean -testcache
	go test -v $$(go list ./... | grep -v vendor) -tags integration

# TODO: удалить лишнее, раскомментировать нужное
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

.PHONY: migrations/gateway
migrations/gateway: postgres/prepare
	docker container run --rm \
	--volume `pwd`/migrations/postgresql:/var/migrations \
	--network host \
	--env POSTGRES_HOST="10.5.0.3" \
	--env POSTGRES_USERNAME="user" \
	--env POSTGRES_PASSWORD="secret" \
	--env POSTGRES_DATABASE="test_service" \
	--env POSTGRES_SSL="disable" \
	--env MIGRATIONS_DIR="changelog" \
	--env GOOSE_ACTION="up" \
	--workdir "/var/migrations" \
	test-service-goose:local \
	./migrate.sh

.PHONY: postgres/prepare
postgres/prepare:
	docker container exec test-service-postgres psql -U user -c "create database test_service"

.PHONY: grpc/authenticator
grpc/authenticator:
	rm -rf src/generated/grpc/authenticator/*
	docker run --rm --volume ".:/test_service" -w "/test_service" \
	test-service-golang-grpc:local \
	protoc -I ./api/grpc --go_out=./src/generated/grpc/authenticator --go_opt=paths=source_relative \
    --go-grpc_out=./src/generated/grpc/authenticator --go-grpc_opt=paths=source_relative \
    authenticator.proto

.PHONY: grpc/addrbook
grpc/addrbook:
	rm -rf src/generated/grpc/addrbook/*
	docker run --rm --volume ".:/test_service" -w "/test_service" \
	test-service-golang-grpc:local \
	protoc -I ./api/grpc --go_out=./src/generated/grpc/addrbook --go_opt=paths=source_relative \
    --go-grpc_out=./src/generated/grpc/addrbook --go-grpc_opt=paths=source_relative \
    address_book.proto

.PHONY: grpc/events
grpc/events:
	rm -rf src/generated/grpc/events/*
	docker run --rm --volume ".:/test_service" -w "/test_service" \
	test-service-golang-grpc:local \
	protoc -I ./api/grpc --go_out=./src/generated/grpc/events --go_opt=paths=source_relative \
    --go-grpc_out=./src/generated/grpc/events --go-grpc_opt=paths=source_relative \
    events_log.proto

.PHONY: swagger/gateway
swagger/gateway:
	docker run --rm --volume ".:/test_service" \
	ghcr.io/ogen-go/ogen:v1.9.0 \
	--package gateway --target test_service/src/generated/swagger/gateway --clean test_service/api/swagger/gateway.yaml
