.PHONY: up down run build test clean

up:
	docker-compose up -d

down:
	docker-compose down

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/
	rm -f app.log
