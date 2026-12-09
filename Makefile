.PHONY: local server build test docker-build docker-run clean lint fmt

APP_NAME=resb

fmt:
	gofmt -s -l -w .

lint: fmt
	golangci-lint run

local:
	go run . local -f='$(file)' $(if $(name),-n='$(name)')

server:
	go run . server

test:
	go test ./...

build:
	go build -o bin/$(APP_NAME)

docker-build:
	docker build --no-cache -t $(APP_NAME) .

docker-run:
	docker run -it --rm -p 9000:9000 $(APP_NAME)

clean:
	rm -rf output
	rm -rf bin/
	@echo "cleaned!"
