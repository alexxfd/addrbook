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

.PHONY: test/integration
test/integration:
	go clean -testcache
	INT_TEST_EVENTSLOG_KAFKA_ENABLED="1" \
	INT_TEST_EVENTSLOG_KAFKA_HOST="localhost:49094" \
	go test -v $$(go list ./... | grep -v vendor) -tags integration
