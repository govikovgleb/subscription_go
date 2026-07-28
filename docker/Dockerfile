FROM golang:1.26-alpine AS base
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download

# Dev-стадия
FROM base AS dev
COPY . .
WORKDIR /app
CMD ["go", "run", "./cmd/api"]

# Production-стадия
FROM base AS prod
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api
EXPOSE 8080
CMD ["./main"]
