# Use official Golang image as builder
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go modules files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the backend code
COPY . .

# Build the binary
RUN go build -o backend .

# Use a small base image for runtime
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/backend .

# Expose port
EXPOSE 8080

# Run backend
CMD ["./backend"]
