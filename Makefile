APP=pinex
PKG=./...
IMG?=theyashdhiman04/pinex:dev

.PHONY: build run test docker kind pinexctl pinexctl-install-completions

build:
	go build -o bin/$(APP) ./cmd/gateway

run:
	set CONFIG_FILE=./configs/config.example.yaml && go run ./cmd/gateway

test:
	go test $(PKG) -v

docker:
	docker build -t $(IMG) -f deployments/docker/Dockerfile .

kind:
	kind create cluster --name aigw || true
	kubectl apply -f deployments/k8s/

pinexctl:
	go build -o bin/pinexctl ./cmd/pinexctl

pinexctl-install-completions: pinexctl
	./bin/pinexctl completions bash > pinexctl.bash || true
	./bin/pinexctl completions zsh > _pinexctl || true
