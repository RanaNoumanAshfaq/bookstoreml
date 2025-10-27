FROM golang:1.20-alpine AS build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o catalog

FROM alpine:3.18
WORKDIR /app
COPY --from=build /app/catalog /app/catalog
COPY books.json /app/books.json
EXPOSE 3002
ENTRYPOINT ["/app/catalog"]
