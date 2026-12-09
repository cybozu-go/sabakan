# Makefile for sabakan

GOPROXY ?= https://golang.flatt.tech
export GOPROXY

# Run tools managed by aqua with $(AQUA_EXEC).
# etcd run by go test is found via $(AQUA_BIN).
AQUA_EXEC = aqua exec --
AQUA_BIN = $(shell aqua root-dir)/bin

# configuration variables
GO_FILES=$(shell find -name '*.go' -not -name '*_test.go')
BUILT_TARGET=sabakan sabactl sabakan-cryptsetup
IMAGE ?= ghcr.io/cybozu-go/sabakan
TAG ?= latest
E2E_OUTPUT=./e2e/output

.PHONY: all
all: build

.PHONY: build
build: $(BUILT_TARGET)
$(BUILT_TARGET): $(GO_FILES) VERSION
	CGO_ENABLED=0 go build -ldflags="-s -w" ./pkg/$@

.PHONY: gqlgen-generate
gqlgen-generate:
	cd gql && go tool gqlgen generate

.PHONY: check-generated
check-generated:
	go mod tidy
	$(MAKE) gqlgen-generate
	git diff --exit-code --name-only

.PHONY: lint
lint:
	$(AQUA_EXEC) golangci-lint run

.PHONY: fmt
fmt:
	$(AQUA_EXEC) golangci-lint fmt

.PHONY: test
test: test-tools
	PATH=$(AQUA_BIN):$$PATH go test -race -v ./...

.PHONY: e2e
e2e: build test-tools
	cd e2e/certs && ./gencerts.sh
	RUN_E2E=1 PATH=$(AQUA_BIN):$$PATH go test -v -count=1 ./e2e

.PHONY: clean
clean:
	rm -f $(BUILT_TARGET)
	rm -rf $(E2E_OUTPUT)

.PHONY: setup-aqua
setup-aqua:
	aqua policy allow ./aqua-policy.yaml
	aqua i -l

.PHONY: test-tools
test-tools:
	aqua i -t test

.PHONY: docker-build
docker-build: build
	cp LICENSE ./docker
	cp ./sabakan ./sabactl ./sabakan-cryptsetup ./docker
	docker build --no-cache -t $(IMAGE):$(TAG) ./docker
	rm ./docker/sabactl ./docker/sabakan ./docker/sabakan-cryptsetup ./docker/LICENSE
