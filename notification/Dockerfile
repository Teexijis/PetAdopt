FROM golang:1.27.4-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

EXPOSE 8082 50053

CMD ["go", "run", "./cmd/app"]