# Build
FROM golang:1.24 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/consumer ./cmd/consumer

# Runtime
FROM gcr.io/distroless/static:nonroot
COPY --from=builder /bin/consumer /consumer
USER nonroot:nonroot
ENTRYPOINT ["/consumer"]
