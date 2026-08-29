FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY . .
RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /src/bootstrap -ldflags="-s -w" .

FROM alpine:3.19 AS export
COPY --from=builder /src/bootstrap /bootstrap
