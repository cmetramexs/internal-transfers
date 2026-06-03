# Stage 1: dev - includes Air for hot-reload
FROM golang:1.25-alpine AS dev

RUN apk add --no-cache git
RUN go install github.com/air-verse/air@latest

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .

EXPOSE 8080
CMD ["air"]

# Stage 2: build - compiles the binary
FROM golang:1.25-alpine AS build

RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bin/transfers .

# Stage 3: prod - minimal runtime image
FROM alpine:3.20 AS prod
COPY --from=build /bin/transfers /bin/transfers
EXPOSE 8080
CMD ["/bin/transfers"]