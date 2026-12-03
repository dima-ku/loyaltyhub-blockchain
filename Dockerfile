FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/loyaltyhub ./cmd/api

FROM alpine:3.21
RUN addgroup -S app && adduser -S -G app app
WORKDIR /app
COPY --from=build /out/loyaltyhub /app/loyaltyhub
COPY migrations /app/migrations
USER app
EXPOSE 8080
ENTRYPOINT ["/app/loyaltyhub"]
