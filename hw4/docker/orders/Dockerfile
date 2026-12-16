FROM golang:1.26-alpine
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
RUN apk add --no-cache postgresql18-client
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /service ./cmd/orders

COPY docker/migrate.sh /migrate.sh
COPY migrations/orders /migrations
CMD ["sh", "/migrate.sh", "/service"]
