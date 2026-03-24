#!make
include .env

run:
	go run main.go

build:
	go build -ldflags "-w -s" -o arcadia_server main.go

start:
	./arcadia_server

watch:
	reflex -s -r '\.go$$' make run

lint:
	golangci-lint run

fix:
	golangci-lint run --fix

test:
	go run tests/run_tests.go

local_seed_dev:
	mysql -uroot -p$(MYSQL_ROOT_PASSWORD) $(MYSQL_DATABASE) < database/seed/arcadia_26.sql

local_seed_prod:
	mysql -uroot -p${MYSQL_ROOT_PASSWORD} arcadia_26 < database/seed/arcadia_26_prod.sql

docker_seed_dev:
	bash scripts/restore_mysql_dump.sh database/seed/arcadia_26.sql

docker_seed_prod:
	bash scripts/restore_mysql_dump.sh database/seed/arcadia_26_prod.sql

docker_test:
	docker exec -t arcadia_server go run tests/run_tests.go

docker_run:
	docker compose up --build -d

docker_down:
	docker compose down

# --- Logs Helpers ---
logs-app:
	docker compose logs -f server

logs-db:
	docker compose logs -f db

logs-all:
	docker compose logs -f
