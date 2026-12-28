
# Stage 1: Build the Go application
FROM golang:1.27.5-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -buildvcs=false \
    -ldflags="-s -w" \
    -o scribble .

# Stage 2: Run the application
FROM scratch

WORKDIR /app

COPY --from=builder /app/scribble .

EXPOSE 8080

USER 10001:10001

ENTRYPOINT ["./scribble"]
