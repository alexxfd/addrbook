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

# TODO addrbook: вкрячить модульные тесты
# .PHONY: test/unit
# test/unit:
# 	go test -v $$(go list ./... | grep -v vendor)

# .PHONY: test/integration
# test/integration:
# 	go clean -testcache
# 	go test -v $$(go list ./... | grep -v vendor) -tags integration
