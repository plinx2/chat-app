package domain

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/plinx2/chat-app/domain/chat"
	"github.com/plinx2/chat-app/domain/knowledge"
)

type AIAssistant struct {
	llm       LLM
	embedder  Embedder
	chat      chat.Repository
	knowledge knowledge.Repository
	storage   chat.Storage
}

func NewAIAssistant(
	llm LLM,
	embedder Embedder,
	repositoryChat chat.Repository,
	repositoryKnowledge knowledge.Repository,
	storage chat.Storage,
) *AIAssistant {
	return &AIAssistant{
		llm:       llm,
		embedder:  embedder,
		chat:      repositoryChat,
		knowledge: repositoryKnowledge,
		storage:   storage,
	}
}

func (a *AIAssistant) StartSession(ctx context.Context, query string, files []*chat.File) (*chat.Session, []*chat.Message, error) {
	sessionID := uuid.New().String()

	for i, file := range files {
		if file.Data != nil {
			continue
		}
		downloadedFile, err := a.storage.DownloadFile(ctx, file)
		if err != nil {
			return nil, nil, err
		}
		files[i] = downloadedFile
	}

	resp, err := a.llm.Request(ctx, Request{
		SessionID: sessionID,
		Memory: []*chat.Message{
			{
				ID:        uuid.New().String(),
				SessionID: sessionID,
				Role:      chat.RoleSystem,
				Content:   "ユーザーとの新しい会話を始めます。最初のメッセージを元にセッションのタイトルを50文字程度で生成してください。タイトルだけを返してください。",
			},
		},
		Content: query,
	})
	if err != nil {
		return nil, nil, err
	}
	if len(resp.Messages) == 0 {
		return nil, nil, fmt.Errorf("no response generated")
	}
	lastMessage := resp.Messages[len(resp.Messages)-1]
	title := lastMessage.Content
	session, err := a.chat.CreateSession(ctx, &chat.Session{
		ID:        sessionID,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})
	if err != nil {
		return nil, nil, err
	}

	session, messages, err := a.sendMessage(ctx, session, query, files)
	if err != nil {
		return nil, nil, err
	}

	return session, messages, nil
}

func (a *AIAssistant) SendMessage(ctx context.Context, sessionID string, query string, files []*chat.File) (*chat.Session, []*chat.Message, error) {
	sessions, err := a.chat.ListSessions(ctx, chat.ListSessionsOptions{
		IDs: []string{sessionID},
	})
	if err != nil {
		return nil, nil, err
	}
	if len(sessions) == 0 {
		return nil, nil, fmt.Errorf("session not found")
	}
	session := sessions[0]

	_, messages, err := a.sendMessage(ctx, session, query, files)
	if err != nil {
		return nil, nil, err
	}
	return session, messages, nil
}

func (a *AIAssistant) sendMessage(ctx context.Context, session *chat.Session, query string, files []*chat.File) (*chat.Session, []*chat.Message, error) {
	// メモリを取得
	memory, err := a.chat.ListMessages(ctx, chat.ListMessagesOptions{
		SessionIDs: []string{session.ID},
	})
	if err != nil {
		return nil, nil, err
	}

	// 知識を取得
	embeddings, err := a.embedder.EmbedForQuery(ctx, query)
	if err != nil {
		return nil, nil, err
	}
	knowledges, err := a.knowledge.Search(ctx, embeddings, 10)
	if err != nil {
		return nil, nil, err
	}

	for i, file := range files {
		if file.Data != nil {
			continue
		}
		downloadedFile, err := a.storage.DownloadFile(ctx, file)
		if err != nil {
			return nil, nil, err
		}
		files[i] = downloadedFile
	}

	// ユーザーのメッセージを保存
	message := &chat.Message{
		ID:        uuid.New().String(),
		SessionID: session.ID,
		Role:      chat.RoleUser,
		Content:   query,
		Files:     files,
		CreatedAt: time.Now(),
	}
	message, err = a.chat.CreateMessage(ctx, message)
	if err != nil {
		return nil, nil, err
	}

	// メモリと知識を結合して、LLMにリクエストを送信
	resp, err := a.llm.Request(ctx, Request{
		SessionID:  session.ID,
		Memory:     memory,
		Knowledges: knowledges,
		Content:    message.Content,
		Files:      message.Files,
	})
	if err != nil {
		return nil, nil, err
	}
	if len(resp.Messages) == 0 {
		return nil, nil, fmt.Errorf("no response generated")
	}

	// LLMからのメッセージを保存
	for _, message := range resp.Messages {
		_, err := a.chat.CreateMessage(ctx, message)
		if err != nil {
			return nil, nil, err
		}
	}

	session.UpdatedAt = time.Now()
	_, err = a.chat.UpdateSession(ctx, session)
	if err != nil {
		return nil, nil, err
	}

	return session, resp.Messages, nil
}
