FROM golang:1.25 AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-X main.version=$(git describe --tags --always --dirty 2>/dev/null || echo dev)" -o /rvtools-job-parser .

FROM registry.access.redhat.com/ubi9/ubi-minimal AS opa-builder

RUN microdnf install -y wget tar gzip && microdnf clean all
WORKDIR /app
RUN mkdir -p policies forklift && \
    wget -q https://github.com/kubev2v/forklift/archive/main.tar.gz && \
    tar -xzf main.tar.gz --strip-components=1 -C forklift && \
    find forklift/validation/policies/io/konveyor/forklift/vmware \
      -name '*.rego' ! -name '*_test.rego' -exec cp {} policies/ \; && \
    rm -rf forklift main.tar.gz

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /rvtools-job-parser /rvtools-job-parser
COPY --from=opa-builder /app/policies /app/policies
USER nonroot:nonroot
ENTRYPOINT ["/rvtools-job-parser"]
