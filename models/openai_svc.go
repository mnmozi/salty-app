package models

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sashabaranov/go-openai"
)

type OpenAIConfig struct {
	APIKey *string
	Model  *string
}

type OpenAIService struct {
	OpenAIConfig *OpenAIConfig
}

func (openai_svc *OpenAIService) Suggest(prompt *string, schema json.Marshaler, ctx context.Context) (*string, error) {
	client := openai.NewClient(*openai_svc.OpenAIConfig.APIKey)

	// Call OpenAI API with JSON Schema
	resp, err := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: *openai_svc.OpenAIConfig.Model, //openai.GPT4oMini,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: `You are a devops engineer that will need to create this file based ont he current info`,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: *prompt, // Use the user input dynamically
			},
		},
		ResponseFormat: &openai.ChatCompletionResponseFormat{
			Type: openai.ChatCompletionResponseFormatTypeJSONSchema,
			JSONSchema: &openai.ChatCompletionResponseFormatJSONSchema{
				Name:   "devops_data_filler",
				Schema: schema,
				Strict: true,
			},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("CreateChatCompletion error: %w", err)
	}
	return &(resp.Choices[0].Message.Content), nil
}
