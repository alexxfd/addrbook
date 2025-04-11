.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/integration
test/integration:
	go clean -testcache
	INT_TEST_KAFKA_HOST="localhost:49094" go test -v $$(go list ./... | grep -v vendor) -tags integration
