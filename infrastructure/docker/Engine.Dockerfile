FROM golang:1.27.4-bookworm
ENV CGO_ENABLED=1
WORKDIR /engine
COPY engine/go.mod engine/go.sum ./
RUN go mod download
COPY engine/ ./
RUN go build -o /usr/local/bin/ ./cmd/...
ENTRYPOINT ["/usr/local/bin/collector"]
CMD ["--help"]
