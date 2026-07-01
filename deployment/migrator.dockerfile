FROM golang:1.25-alpine

WORKDIR /app

RUN apk add --no-cache make ca-certificates git

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

ENV PATH="/root/go/bin:${PATH}"

COPY migrations /migrations

CMD ["goose", "up"]