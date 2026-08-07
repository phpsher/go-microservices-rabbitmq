FROM golang:1.26

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /config
COPY config/config.yaml /config/config.yaml

RUN go build -o notifications-service ./cmd/notifications-service

CMD ["./notifications-service"]