package model

import (
	"context"

	"google.golang.org/genai"
)

type EmbedderGoogle struct {
	client *genai.Client
	model  string
}

func NewEmbedderGoogle(ctx context.Context, opts ...func(*options)) (*EmbedderGoogle, error) {
	options := &options{
		apiKey: "",
		model:  "gemini-embedding-001",
	}
	for _, opt := range opts {
		opt(options)
	}
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: options.apiKey,
	})
	if err != nil {
		return nil, err
	}
	return &EmbedderGoogle{client: client, model: options.model}, nil
}

func (e *EmbedderGoogle) EmbedForQuery(ctx context.Context, query string) ([]float32, error) {
	response, err := e.client.Models.EmbedContent(ctx, e.model, genai.Text(query), &genai.EmbedContentConfig{
		TaskType:             "RETRIEVAL_QUERY",
		OutputDimensionality: e.outputDimensionality(),
	})
	if err != nil {
		return nil, err
	}
	return response.Embeddings[0].Values, nil
}

func (e *EmbedderGoogle) EmbedForDocument(ctx context.Context, title string, document string) ([]float32, error) {
	response, err := e.client.Models.EmbedContent(ctx, e.model, genai.Text(document), &genai.EmbedContentConfig{
		TaskType:             "RETRIEVAL_DOCUMENT",
		Title:                title,
		OutputDimensionality: e.outputDimensionality(),
	})
	if err != nil {
		return nil, err
	}
	return response.Embeddings[0].Values, nil
}

func (e *EmbedderGoogle) outputDimensionality() *int32 {
	outputDimensionality := int32(768)
	return &outputDimensionality
}
