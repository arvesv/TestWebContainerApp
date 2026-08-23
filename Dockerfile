# Stage 1: Build the Go binary
FROM golang:1.27-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod to leverage Docker layer caching for dependency resolution
COPY go.mod ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build a statically-linked binary for Linux
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o server-info ./cmd/web

# Stage 2: Create a minimal, secure runtime image
FROM alpine:3.24

# Run under a non-root system user for security hardening
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

# Set working directory
WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/server-info .

# Expose the port matching the Go server config
EXPOSE 8080

# Execute the server binary
CMD ["./server-info"]
