# Build stage
FROM golang:1.13.8-alpine3.11 as build 
WORKDIR /app
COPY main.go . 
RUN go build -o /app
# Only upload the executable 
# RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o app

# Final stage
# FROM scratch -  Only upload the executable 
FROM alpine:3.11.3
COPY --from=build /app/app /app
EXPOSE 8080
ENTRYPOINT ["/app"]
