BINARY_NAME := rvtools-job-parser
IMAGE_NAME  := rvtools-job-parser
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -ldflags "-X main.version=$(VERSION)"

FORKLIFT_ARCHIVE       := https://github.com/kubev2v/forklift/archive/main.tar.gz
FORKLIFT_TMP_DIR       := /tmp/forklift-policies
OPA_POLICIES_FOLDER    := ./policies
FORKLIFT_POLICIES_PATH := validation/policies/io/konveyor/forklift/vmware

REGISTRY    := quay.io/ctupangiu/rvtools-parser

.PHONY: build clean lint test container push setup-opa-policies clean-opa-policies

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) .

clean: clean-opa-policies
	rm -rf bin/

lint:
	golangci-lint run ./...

test:
	go test ./...

container:
	podman build -f Containerfile -t $(IMAGE_NAME):$(VERSION) .

push: container
	podman tag $(IMAGE_NAME):$(VERSION) $(REGISTRY):$(VERSION)
	podman tag $(IMAGE_NAME):$(VERSION) $(REGISTRY):latest
	podman push $(REGISTRY):$(VERSION)
	podman push $(REGISTRY):latest

setup-opa-policies:
	@echo "Downloading OPA policies from forklift..."
	@mkdir -p $(FORKLIFT_TMP_DIR) $(OPA_POLICIES_FOLDER)
	@curl -sL $(FORKLIFT_ARCHIVE) | tar -xz -C $(FORKLIFT_TMP_DIR) --strip-components=1
	@find $(FORKLIFT_TMP_DIR)/$(FORKLIFT_POLICIES_PATH) \
		-name '*.rego' ! -name '*_test.rego' \
		-exec cp {} $(OPA_POLICIES_FOLDER)/ \;
	@rm -rf $(FORKLIFT_TMP_DIR)
	@echo "OPA policies downloaded to $(OPA_POLICIES_FOLDER)"

clean-opa-policies:
	rm -rf $(OPA_POLICIES_FOLDER)
