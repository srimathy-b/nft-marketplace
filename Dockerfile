FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Install necessary build tools
RUN apk add --no-cache git

# Copy go.mod and go.sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o nft-marketplace ./main.go

# Use a smaller image for the final stage
FROM golang:1.25-alpine

# Set working directory
WORKDIR /app

# Install necessary runtime dependencies
RUN apk --no-cache add tzdata ca-certificates

# Copy the binary from the builder stage
COPY --from=builder /app/nft-marketplace .
COPY --from=builder /app/mail /app/mail
# Make the binary executable
RUN chmod +x ./nft-marketplace

# Debug: List files to verify binary exists
RUN ls -la ./nft-marketplace

# Expose the application ports
EXPOSE 8080 2579

# Run the application
CMD ["./nft-marketplace"]