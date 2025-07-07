dev:
	export ENVIRONMENT=DEVELOPMENT && go run main.go

test:
	export ENVIRONMENT=TEST && go clean -testcache && go test ./controllers

create-databases:
	docker compose up -d

install:
	go mod download

build:
	go build

drop-databases:
	docker rm -f school_postgres
	docker rm -f school_postgres_test

load-sql-file:
	@set -a; \
	. ./.env; \
	docker cp School.sql school_postgres:/tmp/School.sql; \
	docker exec -e PGPASSWORD=$$DATABASE_PASSWORD -i school_postgres \
	psql -U $$DATABASE_USER -d $$DATABASE_NAME -f /tmp/School.sql

	@set -a; \
	. ./.env; \
	docker cp School.sql school_postgres_test:/tmp/School.sql; \
	docker exec -e PGPASSWORD=$$DATABASE_PASSWORD -i school_postgres_test \
	psql -U $$DATABASE_USER -d $$DATABASE_NAME -f /tmp/School.sql

reload-databases:
	$(MAKE) drop-databases
	$(MAKE) create-databases
	sleep 2
	$(MAKE) load-sql-file
