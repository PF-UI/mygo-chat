FROM golang:1.22 AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/ws ./cmd/ws

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /bin/ws /app/ws
COPY env.example /app/.env
ENTRYPOINT ["/app/ws"]

