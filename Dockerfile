# --- Backend (Go): management + delivery API ---
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/gocms ./cmd/server

FROM alpine:3.20
RUN adduser -D -u 10001 app && mkdir -p /data/media && chown -R app /data
COPY --from=build /out/gocms /usr/local/bin/gocms
USER app
ENV MEDIA_DIR=/data/media
EXPOSE 8080 8081
# Run migrations, then start both APIs.
ENTRYPOINT ["sh", "-c", "gocms migrate up && gocms"]
