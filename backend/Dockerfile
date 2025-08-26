# build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /main .
RUN go install github.com/air-verse/air@latest # Install air to GOPATH/bin

# final stage
# Use golang image for final stage to have go tools
FROM golang:1.25-alpine
WORKDIR /app
COPY --from=builder /main .
COPY --from=builder /go/bin/air /usr/local/bin/air 

EXPOSE 8080
CMD ["/usr/local/bin/air"]
