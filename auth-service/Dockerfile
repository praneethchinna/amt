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

# Create uploads directory (if your app saves files here)
RUN mkdir -p uploads

# Expose the Auth Service port
EXPOSE 8081

# Run the executable
CMD ["./server"]
