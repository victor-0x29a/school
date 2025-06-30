dev:
	export ENVIRONMENT=DEVELOPMENT && go run main.go

test:
    export ENVIRONMENT=TEST && go test

run_docker_images:
	sudo docker compose up -d

install_dependencies:
	go mod download

build:
	go build