.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/service
build/service:
	mkdir -p ./bin && go build -o ./bin/eventslog ./cmd/...

.PHONY: build/image
build/image:
	docker build . -f ./Dockerfile -t test-service-eventslog:local && echo "test-service-eventslog:local image was built"

.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/migrations
test/migrations:
	echo "TODO addrbook: implement scylladb migrations"
	exit 1
# 	docker container run --rm \
	--volume `pwd`/migrations/postgresql:/var/migrations \
	--network host \
	--workdir "/var/migrations" \
	test-service-goose:local \
	goose postgres "host=localhost port=45432 user=tester password=megasecret dbname=authenticator_test sslmode=disable" --dir=changelog up

.PHONY: test/integration
test/integration: test/migrations
	go clean -testcache
	INT_TEST_EVENTSLOG_KAFKA_ENABLED="1" \
	INT_TEST_EVENTSLOG_KAFKA_HOST="localhost:49094" \
	INT_TEST_EVENTSLOG_SCYLLA_ENABLED="1" \
	INT_TEST_EVENTSLOG_SCYLLA_HOST="localhost" \
	INT_TEST_EVENTSLOG_SCYLLA_PORT="49042" \
	INT_TEST_EVENTSLOG_SCYLLA_USERNAME="tester" \
	INT_TEST_EVENTSLOG_SCYLLA_PASSWORD="passqwerty" \
	INT_TEST_EVENTSLOG_SCYLLA_KEYSPACE_NAME="eventslog_test" \
	go test -v $$(go list ./... | grep -v vendor) -tags integration
