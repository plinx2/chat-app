# PostgreSQL with pgvector extension
FROM postgres:17

# pgvectorのバージョン
ENV PGVECTOR_VERSION=0.8.0

# 必要なパッケージをインストールしてpgvectorをビルド
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        git \
        build-essential \
        postgresql-server-dev-17 \
        ca-certificates \
        curl \
    # pgvectorをクローンしてビルド
    && cd /tmp \
    && git clone --branch v${PGVECTOR_VERSION} https://github.com/pgvector/pgvector.git \
    && cd pgvector \
    && make \
    && make install \
    # クリーンアップ
    && cd / \
    && rm -rf /tmp/pgvector \
    && apt-get remove -y git build-essential postgresql-server-dev-17 \
    && apt-get autoremove -y \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

# 拡張を有効化するためのSQLスクリプトをコピー
COPY init-pgvector.sql /docker-entrypoint-initdb.d/

# PostgreSQLの標準設定を継承
USER postgres
