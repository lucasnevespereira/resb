.PHONY: local server build test examples docker-build docker-run clean lint fmt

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

# Regenerates the sample PDFs linked from the README, one per template.
examples:
	@for t in $(notdir $(wildcard ui/templates/*)); do \
		go run . -f examples/example.resume.json -t $$t -n examples/example.$$t.pdf && rm examples/example.$$t.html || exit 1; \
	done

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
