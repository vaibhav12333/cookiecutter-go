run:
	go run cmd/main.go

build:
	go build -o ./bin/service cmd/main.go

test:
	go test ./...

docker:
	docker build -t {{cookiecutter.project_slug}} .
