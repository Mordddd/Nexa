# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS build
WORKDIR /app
RUN apk add --no-cache gcc musl-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o /nexora-api ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /nexora-api /app/nexora-api
COPY migrations /app/migrations
EXPOSE 8080
CMD ["/app/nexora-api"]
