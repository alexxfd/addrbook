.PHONY: test/unit
test/unit:
	go test -v $$(go list ./... | grep -v vendor)

.PHONY: test/integration
test/integration:
	go clean -testcache
	INT_TEST_KAFKA_HOST="localhost:49094" \
	INT_TEST_PG_ENABLED="1" \
	INT_TEST_PG_HOST="localhost" \
	INT_TEST_PG_PORT="45432" \
	INT_TEST_PG_USERNAME="tester" \
	INT_TEST_PG_PASSWORD="megasecret" \
	INT_TEST_PG_DB_NAME="tools_test" \
	INT_TEST_SCYLLA_ENABLED="1" \
	INT_TEST_SCYLLA_HOST="localhost" \
	INT_TEST_SCYLLA_PORT="49042" \
	INT_TEST_SCYLLA_USERNAME="tester" \
	INT_TEST_SCYLLA_PASSWORD="passqwerty" \
	INT_TEST_SCYLLA_KEYSPACE_NAME="tools_test" \
	go test -v $$(go list ./... | grep -v vendor) -tags integration
