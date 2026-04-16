FROM golang:alpine AS builder
WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Build the application
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Use a lightweight alpine image for running
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/server .

# Expose the API Gateway port
EXPOSE 8000

# Run the executable
CMD ["./server"]
