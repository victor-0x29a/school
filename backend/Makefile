dev:
	export ENVIRONMENT=DEVELOPMENT && go run main.go

test:
	export ENVIRONMENT=TEST && go test ./controllers

create-databases:
	sudo docker compose up -d

install-dependencies:
	go mod download

build:
	go build

drop-databases:
	docker rm -f school_postgres
	docker rm -f school_postgres_test


load-sql-file-test-environment:
	@set -a; \
	. ./.env; \
	docker cp School.sql school_postgres_test:/tmp/School.sql; \
	docker exec -e PGPASSWORD=$$DATABASE_PASSWORD -it school_postgres_test \
	psql -U $$DATABASE_USER -d $$DATABASE_NAME -f /tmp/School.sql


load-sql-file:
	@set -a; \
	. ./.env; \
	docker cp School.sql school_postgres:/tmp/School.sql; \
	docker exec -e PGPASSWORD=$$DATABASE_PASSWORD -it school_postgres \
	psql -U $$DATABASE_USER -d $$DATABASE_NAME -f /tmp/School.sql
