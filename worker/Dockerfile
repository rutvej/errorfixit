FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY go.* ./
COPY . .
RUN go build -o /worker ./

FROM alpine:3.18
COPY --from=builder /worker /worker
CMD ["/worker"]
