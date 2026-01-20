# --- build stage ---
FROM golang:1.25.4 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# --- runtime stage ---
FROM gcr.io/distroless/base-debian12

WORKDIR /

COPY --from=builder /bin/api /api

EXPOSE 8080
USER 65532:65532

ENTRYPOINT ["/api"]
