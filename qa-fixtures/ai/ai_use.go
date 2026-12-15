// Package aiuse holds AI usage planted on purpose: see expected-findings.json. Nothing here runs.
package aiuse

import (
	"context"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/ollama/ollama/api"
	openaisdk "github.com/openai/openai-go"
	"github.com/tmc/langchaingo/llms/openai"
)

// We compared gpt-4-turbo last year and dropped it (a comment is not usage).
const PrinterModel = "LaserJet-4000"

func Chat(ctx context.Context) {
	client := openaisdk.NewClient()
	client.Chat.Completions.New(ctx, openaisdk.ChatCompletionNewParams{Model: "gpt-4o-mini"})
	client.Embeddings.New(ctx, openaisdk.EmbeddingNewParams{Model: "text-embedding-3-small"})
}

func Claude(ctx context.Context) {
	client := anthropic.NewClient()
	client.Messages.New(ctx, anthropic.MessageNewParams{Model: "claude-sonnet-4-5", MaxTokens: 256})
}

func Chain() { openai.New(openai.WithModel("gpt-4.1")) }

func Local(ctx context.Context, c *api.Client) {
	c.Chat(ctx, &api.ChatRequest{Model: "llama3.1:8b"}, nil)
}

func Direct() { http.Get("https://api.mistral.ai/v1/chat/completions") }
