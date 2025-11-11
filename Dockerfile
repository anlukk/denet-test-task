FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates

WORKDIR /app

COPY . .

RUN go mod tidy
RUN CGO_ENABLED=0 go build -o main cmd/main.go

RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

FROM alpine:latest

COPY --from=builder /main /main
COPY --from=builder /go/bin/migrate /usr/local/bin/migrate
COPY /migrations /migrations

EXPOSE 8080

CMD ["/main"]
