BINARY := build/api
PKG := ./...
IMAGE := payload-service:local

.PHONY: build run test race vet fmt tidy docker-build compose-up compose-down k8s-apply k8s-delete clean

build:
	mkdir -p build
	CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o $(BINARY) ./cmd/api

run:
	go run ./cmd/api

test:
	go test $(PKG)

race:
	go test -race $(PKG)

vet:
	go vet $(PKG)

fmt:
	gofmt -w cmd internal

tidy:
	go mod tidy

docker-build:
	docker build -t $(IMAGE) .

compose-up:
	docker compose up --build

compose-down:
	docker compose down -v

k8s-apply:
	kubectl apply -f deploy/k8s

k8s-delete:
	kubectl delete -f deploy/k8s

clean:
	rm -rf build
