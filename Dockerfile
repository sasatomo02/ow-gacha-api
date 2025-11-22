# Use official Go image
FROM golang:1.25

# Set working directory
WORKDIR /app

# Copy go.mod and go.sum first for caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary
RUN go build -o main .

# Expose the port your Gin app listens on
EXPOSE 8080

# Run the binary
CMD ["./main"]
