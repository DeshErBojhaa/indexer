BINARY ?= indexer
BIN_DIR ?= bin
IMAGE ?= indexer
TAG ?= latest
DOCKERFILE ?= Dockerfile
DOCKER_RUN_FLAGS ?= --rm -v "$(PWD)":/data -w /data

.PHONY: build test lint run run-print clean docker-build docker-run docker-run-print

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY) .

test:
	go test ./...

lint:
	@fmt_out=$$(gofmt -l .); \
	if [ -n "$$fmt_out" ]; then \
		echo "gofmt needed on:"; \
		echo "$$fmt_out"; \
		exit 1; \
	fi
	go vet ./...

run: build
	./$(BIN_DIR)/$(BINARY)

run-print: build
	./$(BIN_DIR)/$(BINARY) --print

docker-build:
	docker build -f $(DOCKERFILE) -t $(IMAGE):$(TAG) .

docker-run:
	docker run $(DOCKER_RUN_FLAGS) $(IMAGE):$(TAG)

docker-run-print:
	docker run $(DOCKER_RUN_FLAGS) $(IMAGE):$(TAG) --print

clean:
	rm -rf $(BIN_DIR) indexer.db
