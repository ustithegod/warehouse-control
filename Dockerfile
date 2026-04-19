FROM golang:1.25.5-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /warehouse-control ./cmd/server

FROM alpine:3.21

WORKDIR /app

COPY --from=build /warehouse-control /usr/local/bin/warehouse-control
COPY config ./config

EXPOSE 8080

CMD ["warehouse-control"]
