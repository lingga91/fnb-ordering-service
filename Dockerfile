FROM golang:1.25-bookworm AS dev
WORKDIR /app
RUN go install github.com/air-verse/air@latest
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.22.1
COPY go.mod go.sum ./
RUN go mod download
CMD ["sh", "/app/entrypoint.sh"]
