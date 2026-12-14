FROM golang:1.26.4-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app/transfer ./cmd/transfer

EXPOSE 8080

FROM alpine:3.25.0

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /app/transfer /app/transfer

CMD ["/app/transfer"]