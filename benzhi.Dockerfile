FROM golang:1.26.2-alpine

ENV GOTOOLCHAIN=local
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build ./...

EXPOSE 8080
CMD ["go", "run", "./cmd/garden-server"]
