.PHONY: default
default:
	echo "please set target to build"
	exit 1

.PHONY: build/image/goose
build/image/goose:
	docker build ./local/docker/goose-migrator -f ./local/docker/goose-migrator/Dockerfile -t test-service-goose:local && echo "test-service-goose:local image was built"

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
