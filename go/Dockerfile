# Orchestrator: Go app (CGO disabled for portable build; use transformer_go fallback)
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /orchestrator .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /orchestrator /orchestrator
EXPOSE 8081
ENV PORT=8081
CMD ["/orchestrator"]
