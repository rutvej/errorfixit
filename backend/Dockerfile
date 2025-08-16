FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY go.* ./
RUN go env -w GOPRIVATE=''
COPY . .
RUN go build -o /backend ./

FROM alpine:3.18
COPY --from=builder /backend /backend
EXPOSE 8080
CMD ["/backend"]
