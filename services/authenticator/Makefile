.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/service
build/service:
	mkdir -p ./bin && go build -o ./bin/authenticator ./cmd/...

.PHONY: build/image
build/image:
	docker build . -f ./Dockerfile -t test-service-authenticator:local && echo "test-service-authenticator:local image was built"

.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/migrations
test/migrations:
	echo "TODO addrbook: допилить"
	exit 1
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

.PHONY: test/integration
test/integration: test/migrations
	# TODO addrbook: накатить миграции (сама СУБД будет поднята через compose для тестовой инфры)
	go clean -testcache
	INT_TEST_KAFKA_HOST="localhost:49094" \
	INT_TEST_PG_ENABLED="1" \
	INT_TEST_PG_HOST="localhost" \
	INT_TEST_PG_PORT="45432" \
	INT_TEST_PG_USERNAME="tester" \
	INT_TEST_PG_PASSWORD="megasecret" \
	INT_TEST_PG_DB_NAME="authenticator_test" \
	go test -v $$(go list ./... | grep -v vendor) -tags integration
