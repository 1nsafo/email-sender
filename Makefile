.PHONY: help run build tidy docker-up docker-down docker-logs psql

help:
	@echo "make run          - запустить локально"
	@echo "make build        - собрать бинарник"
	@echo "make tidy         - зависимости"
	@echo "make docker-up    - поднять всё"
	@echo "make docker-down  - остановить"
	@echo "make docker-logs  - логи приложения"
	@echo "make psql         - psql"

run:
	go run ./cmd/app

build:
	mkdir -p bin
	go build -o bin/app ./cmd/app

tidy:
	GOSUMDB=off GOPROXY=https://proxy.golang.org,direct go mod tidy

docker-up:
	docker compose -f deployments/docker-compose.yml up -d

docker-down:
	docker compose -f deployments/docker-compose.yml down

docker-logs:
	docker compose -f deployments/docker-compose.yml logs -f app

psql:
	docker exec -it mailer_postgres psql -U app -d mailer