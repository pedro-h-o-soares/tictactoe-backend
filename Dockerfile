FROM golang:1.25-alpine AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
EXPOSE 8080
COPY --from=builder /app/server /server
ENTRYPOINT ["/server"]
