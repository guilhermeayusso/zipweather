FROM golang:1.23-alpine AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o zipweather ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/zipweather .
COPY .env .env
EXPOSE 8080
CMD ["./zipweather"]