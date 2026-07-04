FROM golang:1.22-alpine AS builder

WORKDIR /build

ENV GOSUMDB=off
ENV GOPROXY=https://proxy.golang.org,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/email-sender ./cmd/app

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/email-sender .

EXPOSE 8082

CMD ["./email-sender"]