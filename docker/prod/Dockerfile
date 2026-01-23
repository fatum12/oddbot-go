FROM golang:1.25-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build --ldflags="-s -w" -o oddbot

FROM alpine:3.23

WORKDIR /app

COPY --from=builder --chmod=755 /app/oddbot .

USER nobody

CMD ["./oddbot"]
