# STAGE 1: билдим go-приложение
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /app

COPY scrapper/go.mod scrapper/go.sum ./
RUN go mod download

COPY scrapper/ ./

RUN go build -trimpath -o /scrapper ./cmd


# STAGE 2: сборка проекта в чистом образе 
FROM alpine:3.21

RUN apk add --no-cache ca-certificates nginx

COPY --from=builder /scrapper /scrapper/
COPY --from=builder /app/html /html
COPY nginx.conf nginx.conf


EXPOSE 8008

CMD ["nginx", "-c", "/nginx.conf", "-g", "daemon off;"]