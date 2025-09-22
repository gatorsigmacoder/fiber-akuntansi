# Build Stage
FROM golang:1.23 AS build
WORKDIR /app
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o migrate ./cmd/migrate/migration.go

# Run Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=build /app/app .
COPY --from=build /app/migrate .
COPY .env . 
RUN chmod +x ./app ./migrate
CMD ["./app"]