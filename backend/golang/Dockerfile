# Build stage
FROM golang:1.13.8-alpine3.11 as build

WORKDIR /app

# Copy go.mod and go.sum files first to leverage Docker cache
COPY go.mod go.sum ./

# Download all dependencies. This helps in leveraging Docker caching.
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app
RUN CGO_ENABLED=0 go build -o app

# Final stage
FROM alpine:3.11.3

# Copy the executable from the build stage
COPY --from=build /app/app /app

# Expose the port the app runs on
EXPOSE 8080

# Command to run the executable
ENTRYPOINT ["/app"]
