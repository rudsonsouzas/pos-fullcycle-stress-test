FROM golang:1.24.6 AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /stress-test-cli .

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /stress-test-cli .

ENTRYPOINT ["./stress-test-cli"]
