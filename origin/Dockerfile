FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /origin .

FROM alpine:3.19
COPY --from=builder /origin /origin
EXPOSE 8082
CMD ["/origin"]
