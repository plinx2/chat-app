//go:build wireinject
// +build wireinject

package main

import (
	"context"
	"database/sql"
	"log"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/wire"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/plinx2/chat-app/domain"
	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/domain/knowledge"
	"github.com/plinx2/chat-app/env"
	"github.com/plinx2/chat-app/model"
	"github.com/plinx2/chat-app/repository"
	"github.com/plinx2/chat-app/repository/ent"
	"github.com/plinx2/chat-app/server/api"
	"github.com/plinx2/chat-app/server/mcp"
	"github.com/plinx2/chat-app/storage"
)

const (
	EnvDatabaseURL    = "DATABASE_URL"
	EnvGeminiAPIKey   = "GEMINI_API_KEY"
	EnvGeminiModel    = "GEMINI_MODEL"
	EnvEmbeddingModel = "EMBEDDING_MODEL"
	EnvStorageBase    = "STORAGE_BASE"
)

func provideEntClient() *ent.Client {
	db, err := sql.Open("pgx", env.String(EnvDatabaseURL, ""))
	if err != nil {
		log.Fatalf("failed opening connection to postgres: %v", err)
	}
	drv := entsql.OpenDB(dialect.Postgres, db)
	return ent.NewClient(ent.Driver(drv), ent.Debug())
}

var repositorySet = wire.NewSet(
	provideEntClient,
	repository.NewRepositoryChat,
	wire.Bind(new(chat.Repository), new(*repository.RepositoryChat)),
	repository.NewRepositoryKnowledge,
	wire.Bind(new(knowledge.Repository), new(*repository.RepositoryKnowledge)),
)

func provideLLM(ctx context.Context) (domain.LLM, error) {
	return model.NewGemini(
		ctx,
		model.WithAPIKey(env.String(EnvGeminiAPIKey, "")),
		model.WithModel(env.String(EnvGeminiModel, "gemini-2.5-flash")),
	)
}

func provideEmbedder(ctx context.Context) (domain.Embedder, error) {
	return model.NewEmbedderGoogle(
		ctx,
		model.WithAPIKey(env.String(EnvGeminiAPIKey, "")),
		model.WithModel(env.String(EnvEmbeddingModel, "gemini-embedding-001")),
	)
}

var modelSet = wire.NewSet(
	provideLLM,
	provideEmbedder,
)

func provideStorage() (chat.Storage, error) {
	return storage.NewStorageLocal(env.String(EnvStorageBase, "/tmp/chat-app"))
}

var storageSet = wire.NewSet(
	provideStorage,
)

var applicationSet = wire.NewSet(
	domain.NewAIAssistant,
	domain.NewKnowledgeManager,
)

var handlerSet = wire.NewSet(
	api.NewHandlerKnowledge,
	api.NewHandlerChat,
)

func InitializeAPI(ctx context.Context) (*api.Server, error) {
	wire.Build(
		repositorySet,
		modelSet,
		storageSet,
		applicationSet,
		handlerSet,
		api.NewServer,
	)
	return nil, nil
}

var toolSet = wire.NewSet(
	mcp.NewToolKnowledge,
)

func InitializeMCP(ctx context.Context, opts ...func(*mcp.Server)) (*mcp.Server, error) {
	wire.Build(
		repositorySet,
		modelSet,
		applicationSet,
		toolSet,
		mcp.NewServer,
	)
	return nil, nil
}
