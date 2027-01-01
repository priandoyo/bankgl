# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o bankgl .

# Runtime stage
FROM alpine:3.21

WORKDIR /app

RUN addgroup -S bankgl && adduser -S bankgl -G bankgl

COPY --from=builder /app/bankgl /app/bankgl

USER bankgl

EXPOSE 8080

CMD ["/app/bankgl"]
