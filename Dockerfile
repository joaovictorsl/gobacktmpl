FROM golang:1.26.1-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build the Go application
# CGO_ENABLED=0 disables CGO, creating a statically linked binary
# GOOS=linux specifies the target OS
# -o main specifies the output executable name
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main cmd/rest/main.go

FROM scratch

WORKDIR /app/

COPY --from=build /app/main .
COPY --from=build /app/config.yml .

EXPOSE 8000

CMD ["./main"]