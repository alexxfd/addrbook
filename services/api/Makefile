.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/image/grpc
build/image/grpc:
	docker build ./docker/golang-grpc -f ./docker/golang-grpc/Dockerfile -t test-service-golang-grpc:local && echo "test-service-golang-grpc:local image was built"

.PHONY: grpc/authenticator
grpc/authenticator:
	rm -rf generated/grpc/authenticator/*
	mkdir -p generated/grpc/authenticator
	docker run --rm --volume ".:/mounted" -w "/mounted" \
	test-service-golang-grpc:local \
	protoc -I ./apis/grpc --go_out=./generated/grpc/authenticator --go_opt=paths=source_relative \
    --go-grpc_out=./generated/grpc/authenticator --go-grpc_opt=paths=source_relative \
    authenticator.proto

.PHONY: grpc/addrbook
grpc/addrbook:
	rm -rf generated/grpc/addrbook/*
	mkdir -p generated/grpc/addrbook
	docker run --rm --volume ".:/mounted" -w "/mounted" \
	test-service-golang-grpc:local \
	protoc -I ./apis/grpc --go_out=./generated/grpc/addrbook --go_opt=paths=source_relative \
    --go-grpc_out=./generated/grpc/addrbook --go-grpc_opt=paths=source_relative \
    address_book.proto

.PHONY: grpc/eventslog
grpc/eventslog:
	rm -rf generated/grpc/eventslog/*
	mkdir -p generated/grpc/eventslog
	docker run --rm --volume ".:/mounted" -w "/mounted" \
	test-service-golang-grpc:local \
	protoc -I ./apis/grpc --go_out=./generated/grpc/eventslog --go_opt=paths=source_relative \
    --go-grpc_out=./generated/grpc/eventslog --go-grpc_opt=paths=source_relative \
    events_log.proto

.PHONY: swagger/gateway
swagger/gateway:
	docker run --rm --volume ".:/mounted" \
	ghcr.io/ogen-go/ogen:v1.9.0 \
	--package gateway --target mounted/generated/swagger/gateway --clean mounted/apis/swagger/gateway.yaml

.PHONY: test/e2e
test/e2e:
	go clean -testcache
	GATEWAY_IS_ENABLED="1" \
	GATEWAY_HOST="localhost:42000" \
	GATEWAY_TLS="1" \
	GATEWAY_CA_PATH="/Users/aleksey.fadeev/personal/alexfd/test_project/tls/certs/rootCA.pem" \
	GATEWAY_ADMIN_TOKEN="megasecrettoken" \
	go test -v $$(go list ./... | grep -v vendor) -tags e2e
