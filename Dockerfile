# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod init book-api || true
RUN go get github.com/gorilla/mux github.com/google/uuid
RUN CGO_ENABLED=0 GOOS=linux go build -o book-api main.go

# Final stage
# sets the base image.
FROM alpine:latest  
# sets the working directory.
WORKDIR /root/
#brings the code inside.
COPY --from=builder /app/book-api .
COPY --from=builder /app/data ./data
EXPOSE 8080
#runs the compiled app.
CMD ["./book-api"]