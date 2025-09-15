.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/service
build/service:
	mkdir -p ./bin && go build -o ./bin/addressbook ./cmd/...

.PHONY: build/image
build/image:
	docker build . -f ./Dockerfile -t test-service-addressbook:local && echo "test-service-addressbook:local image was built"

.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/integration
test/integration:
	go clean -testcache
	echo "not implemented"
	exit 1
# 	INT_TEST_EVENTSLOG_KAFKA_ENABLED="1" \
# 	INT_TEST_EVENTSLOG_KAFKA_HOST="localhost:49094" \
# 	INT_TEST_EVENTSLOG_SCYLLA_ENABLED="1" \
# 	INT_TEST_EVENTSLOG_SCYLLA_HOST="localhost" \
# 	INT_TEST_EVENTSLOG_SCYLLA_PORT="49042" \
# 	INT_TEST_EVENTSLOG_SCYLLA_USERNAME="tester" \
# 	INT_TEST_EVENTSLOG_SCYLLA_PASSWORD="passqwerty" \
# 	INT_TEST_EVENTSLOG_SCYLLA_MIGRATOR_USERNAME="superuser" \
# 	INT_TEST_EVENTSLOG_SCYLLA_MIGRATOR_PASSWORD="Upyachka123!" \
# 	INT_TEST_EVENTSLOG_SCYLLA_KEYSPACE_NAME="eventslog_test" \
# 	go test -v $$(go list ./... | grep -v vendor) -tags integration
