# Build Stage
FROM golang:alpine AS builder

# Install CA certificates and tzdata (crucial for time/cron libraries)
RUN apk update && apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app. Disable CGO for statically linked binary.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/main.go

# Run Stage
# Using scratch for the absolute smallest possible image
FROM scratch

# Copy root certificates and tzdata from the builder stage (makes it cron-compatible and able to do HTTPS)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo/

WORKDIR /app

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Command to run the executable
CMD ["./main"]
