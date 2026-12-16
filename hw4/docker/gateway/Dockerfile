FROM golang:1.26-alpine
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN go build -o /service ./cmd/gateway

CMD ["/service"]
