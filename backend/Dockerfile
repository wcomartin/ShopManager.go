# build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
RUN apk add --no-cache build-base
COPY . .
ENV CGO_ENABLED=1
RUN go build -o /main .

# final stage
# Use golang image for final stage to have go tools
FROM golang:1.25-alpine
WORKDIR /app
COPY --from=builder /main .
RUN apk add --no-cache sqlite-libs

EXPOSE 8080
CMD ["/app/main"]
