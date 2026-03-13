package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

const openAIBaseURL = "https://api.openai.com/v1"

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type CompletionResult struct {
	Content      string
	InputTokens  int
	OutputTokens int
}

type OpenAIService struct {
	apiKey string
	model  string
	client *http.Client
}

func NewOpenAIService(apiKey, model string) *OpenAIService {
	return &OpenAIService{apiKey: apiKey, model: model, client: &http.Client{}}
}

// Complete calls the Responses API used by newer OpenAI models.
// The first message with role "system" is extracted as the instructions field;
// remaining messages are passed as input.
func (s *OpenAIService) Complete(ctx context.Context, messages []Message) (CompletionResult, error) {
	var instructions string
	var input []Message

	for _, m := range messages {
		if m.Role == "system" && instructions == "" {
			instructions = m.Content
		} else {
			input = append(input, m)
		}
	}

	payload := map[string]any{
		"model": s.model,
		"input": input,
	}
	if instructions != "" {
		payload["instructions"] = instructions
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return CompletionResult{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, openAIBaseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return CompletionResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return CompletionResult{}, err
	}
	defer resp.Body.Close()

	var result struct {
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
		Usage struct {
			InputTokens  int `json:"input_tokens"`
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return CompletionResult{}, err
	}
	if result.Error != nil {
		return CompletionResult{}, fmt.Errorf("openai: %s", result.Error.Message)
	}

	for _, out := range result.Output {
		if out.Type == "message" {
			for _, c := range out.Content {
				if c.Type == "output_text" && c.Text != "" {
					return CompletionResult{
						Content:      c.Text,
						InputTokens:  result.Usage.InputTokens,
						OutputTokens: result.Usage.OutputTokens,
					}, nil
				}
			}
		}
	}

	return CompletionResult{}, fmt.Errorf("openai: no text output in response")
}
