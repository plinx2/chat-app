FROM golang:1.25-alpine AS deps

# 必要なパッケージをインストール
RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

# go.modとgo.sumをコピーして依存関係をキャッシュ
COPY go.mod go.sum ./
RUN go mod download

FROM deps AS builder

# ソースコードをコピー
COPY . .

# ビルド
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/api ./cmd/api

FROM alpine:latest AS runner

# CA証明書をインストール（HTTPS通信用）
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# ビルドされたバイナリをコピー
COPY --from=builder /app/bin/api /app/bin/api

EXPOSE 8080

ENV PORT 8080

ENTRYPOINT ["/app/bin/api"]

CMD ["server"]

FROM deps AS dev

WORKDIR /app

# ソースコードをコピー
COPY . .

ENTRYPOINT ["go", "tool", "air"]

CMD ["server"]
