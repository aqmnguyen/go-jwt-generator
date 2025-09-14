ARG APP_DIR=/app

FROM golang:1.22.5-alpine AS builder

WORKDIR ${APP_DIR}

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server

FROM alpine:latest

WORKDIR ${APP_DIR}

COPY --from=builder ${APP_DIR}/server .

ENV PORT=8080
EXPOSE 8080

CMD ["./server"]