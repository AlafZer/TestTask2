FROM golang:latest AS builder

WORKDIR /src

COPY ./go.mod ./go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/test-service "./cmd"

FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache curl

COPY --from=builder /app/test-service /app/test-service
COPY config.yaml /app/config.yaml

CMD ["/app/test-service"]