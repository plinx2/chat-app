# Chat App

Next.js + Go で構築された AI チャットアプリケーションです。

## 設計思想

### コンセプト：「自分をもう一人作る」

自分の作業環境で常駐させ、自分と同じ判断基準・知識を有する AI エージェントを育てるためのアプリケーションです。

**特徴：**

- [Devin](https://www.cognition.ai/devin) のナレッジ機能にインスパイアされた設計
- ナレッジを簡単に蓄積・活用できるシンプルな仕組み
- 蓄積したナレッジがチャット送信時に自動的にコンテキストとして使用される

### アーキテクチャの柔軟性

本アプリケーションは**インターフェース駆動設計**を採用しており、各コンポーネントを自由に差し替え可能です。

#### データ層の柔軟性

- **デフォルト実装**: Ent ORM + PostgreSQL（ナレッジ・メッセージ DB）
- **カスタマイズ例**:
  - AWS Bedrock AgentCore Memory をメッセージ履歴として使用
  - 他の ORM やデータベースへの切り替えが容易

#### RAG（Retrieval-Augmented Generation）の柔軟性

RAG を自前実装しているため、各コンポーネントを個別に選択・組み合わせ可能：

- **ベクトルストア**: PostgreSQL pgvector / AWS OpenSearch / Pinecone など
- **LLM**: Gemini / Claude / GPT など
- **エンベディングモデル**: Google / OpenAI / Cohere など

> **Note**: Vertex AI RAG Engine のようなマネージドサービスを使う場合は追加実装が必要ですが、
> あらゆるコンポーネントを自由に組み合わせられる柔軟性があります。

### MCP（Model Context Protocol）統合

蓄積したナレッジは **MCP Server** を通じて Cursor などのエディタから直接参照可能：

- 開発時に自分の知識を持ったエージェントが支援
- コンテキストを共有した状態でコーディング
- 開発速度の大幅な向上を実現

## 技術スタック

### Frontend

- **Next.js 16** - React フレームワーク（App Router）
- **TypeScript** - 型安全性
- **Tailwind CSS 4** - スタイリング
- **shadcn/ui** - UI コンポーネント
- **openapi-typescript + openapi-fetch** - 型安全な API クライアント

### Backend

- **Go 1.25** - バックエンド API
- **Ent** - ORM
- **PostgreSQL + pgvector** - データベース
- **Gemini API** - AI 統合

## クイックスタート

### Docker Compose での起動（推奨）

最も簡単な起動方法です。すべてのサービスが自動的に起動します。

```bash
# 環境変数を設定
cp .env.example .env
# .env ファイルを編集して GEMINI_API_KEY を設定

# マイグレーション実行
docker compose --profile task up migrate

# 全サービスを起動（ホットリロード有効）
docker compose up

# または watch モードで起動（ファイル変更を自動検知）
docker compose watch
```

起動後、以下の URL でアクセス可能（デフォルトポート）：

- **Frontend**: http://localhost:3000 （環境変数 `FRONTEND_HOST_PORT` で変更可能）
- **Backend API**: http://localhost:8080 （環境変数 `API_HOST_PORT` で変更可能）
- **MCP Server**: http://localhost:8081 （環境変数 `MCP_HOST_PORT` で変更可能）

> **Note**: ポート番号は `.env` ファイルの環境変数で変更できます。デフォルト値は上記の通りです。

### ローカル開発（Docker なし）

#### 1. データベース（PostgreSQL）を起動

```bash
docker compose up postgres -d
```

#### 2. バックエンドを起動

```bash
cd backend

# 依存関係のインストール
go mod download

# マイグレーション実行
go run ./cmd/api migrate

# APIサーバー起動
go run ./cmd/api server
```

#### 3. フロントエンドを起動

```bash
cd frontend

# 依存関係のインストール
pnpm install

# 型定義の生成
pnpm run generate:api

# 開発サーバー起動
pnpm dev
```

## プロジェクト構造

```
chat-app/
├── backend/          # Go バックエンド
│   ├── cmd/
│   │   └── api/     # エントリーポイント
│   ├── domain/      # ビジネスロジック
│   ├── repository/  # データアクセス層
│   └── server/      # HTTPサーバー
├── frontend/         # Next.js フロントエンド
│   └── src/
│       ├── app/     # ページ（Server Components）
│       ├── actions/ # Server Actions
│       └── components/  # UIコンポーネント
├── docker/           # Docker設定
└── compose.yaml      # Docker Compose設定
```

## Docker 設定

このプロジェクトは**マルチステージビルド**を採用しています。

### 開発環境（dev ステージ）

- ✅ **ホットリロード対応** - ファイル変更が即座に反映
- ✅ **watch モード** - Docker Compose の file watch 機能を使用
- ✅ **高速起動** - ビルド不要

### 本番環境（runner/builder ステージ）

- ✅ **最適化済み** - 最小限のイメージサイズ
- ✅ **セキュア** - 非 root ユーザーで実行
- ✅ **高速** - ビルド済みバイナリ/アセット

詳細は以下を参照：

- [Frontend Docker ガイド](./frontend/DOCKER.md)
- Backend Dockerfile: `backend/cmd/api/Dockerfile`

## 環境変数

### 必須

- `GEMINI_API_KEY` - Gemini API キー

### オプション（データベース）

- `POSTGRES_DB` - データベース名（デフォルト: `chatapp`）
- `POSTGRES_USER` - データベースユーザー（デフォルト: `postgres`）
- `POSTGRES_PASSWORD` - データベースパスワード（デフォルト: `postgres`）
- `DB_HOST_PORT` - ホストからアクセスする PostgreSQL ポート（デフォルト: `5432`）

### オプション（ポート設定）

以下の環境変数で各サービスのホストポートを変更できます。

- `FRONTEND_HOST_PORT` - フロントエンドのポート（デフォルト: `3000`）
  → http://localhost:${FRONTEND_HOST_PORT} でアクセス
- `API_HOST_PORT` - バックエンド API のポート（デフォルト: `8080`）
  → http://localhost:${API_HOST_PORT} でアクセス
- `MCP_HOST_PORT` - MCP Server のポート（デフォルト: `8081`）
  → http://localhost:${MCP_HOST_PORT} でアクセス

## 開発ワークフロー

### ホットリロード開発

```bash
# watch モードで起動（推奨）
docker compose watch

# 変更があると自動的に:
# - ソースコードが同期される
# - 必要に応じて再ビルド
# - サービスが再起動
```

### API スキーマの更新

バックエンドの API が変更された場合：

```bash
# フロントエンドの型定義を再生成
cd frontend
pnpm run generate:api
```

Docker Compose 使用時は、builder ステージで自動的に実行されます。

### データベースマイグレーション

```bash
# マイグレーション実行
docker compose --profile task up migrate

# または手動で
docker compose exec api /app/bin/api migrate
```

## 機能

### チャット機能

- ✅ AI チャット（Gemini 統合）
- ✅ セッション管理
- ✅ メッセージ履歴
- ✅ Markdown レンダリング
- ⏳ ファイルアップロード（未実装）

### Knowledge 管理

- ✅ Knowledge CRUD
- ✅ タグ付け
- ✅ Markdown 対応
- ✅ ベクトル検索（pgvector）
- ⏳ ファイルアップロード（未実装）

### UI/UX

- ✅ Server Component と Client Component の適切な分離
- ✅ shadcn/ui による統一デザイン
- ✅ トースト通知
- ✅ レスポンシブデザイン

### 今後の実装予定

- 📁 ファイルアップロード機能
  - チャットへのファイル添付
  - Knowledge への画像・ドキュメント登録
  - ファイルプレビュー

## アーキテクチャ

### フロントエンド

**Server Component (SRC)** と **Client Component (CRC)** を適切に分離：

```
Server Component (page.tsx)
  ↓ 初期データ取得
  ↓ props で渡す
Client Component (_components/*.tsx)
  ↓ ユーザー操作
  ↓ Server Actions 呼び出し
Backend API
```

### API 通信

すべての API 呼び出しは**Server Actions**経由：

- ✅ サーバーサイドで実行（Docker 内でサービス名が使える）
- ✅ 型安全（openapi-fetch）
- ✅ エラーハンドリング統一
- ✅ クライアントバンドルサイズ削減

## トラブルシューティング

### ホットリロードが効かない

```bash
# watch モードで起動
docker compose watch

# ログを確認
docker compose logs -f frontend
```

### API 接続エラー

```bash
# バックエンドが起動しているか確認
docker compose ps

# ログを確認
docker compose logs -f api
```

### データベース接続エラー

```bash
# データベースのヘルスチェック
docker compose ps postgres

# マイグレーションを実行
docker compose --profile task up migrate
```

## 本番環境デプロイ

### Docker Compose（本番用）

```bash
# 本番用イメージをビルド
docker compose -f compose.prod.yaml build

# 本番環境で起動
docker compose -f compose.prod.yaml up -d
```

（注: `compose.prod.yaml` は別途作成が必要です）

## ライセンス

MIT

## 貢献

プルリクエストを歓迎します！
