package gigachat

import (
	"context"
	"github.com/go-resty/resty/v2"
)

type CompletionsRequest struct {
	Model        Model         `json:"model"`
	Messages     []ChatMessage `json:"messages"`
	FunctionCall FunctionCall  `json:"function_call,omitempty"`
}

type CompletionsResponse struct {
	Choices []Choice `json:"choices"`
}

func (c *Client) Completions(ctx context.Context, req *CompletionsRequest) (*CompletionsResponse, error) {
	if req.Model == "" {
		req.Model = ModelGigaChatLatest
	}
	result := &CompletionsResponse{}
	_, err := c.sendRequest(ctx, resty.MethodPost, "/chat/completions", req, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (c *Client) SingleCompletion(ctx context.Context, message string) (*CompletionsResponse, error) {
	return c.Completions(ctx, &CompletionsRequest{
		Messages: []ChatMessage{
			{
				Role:    RoleUser,
				Content: message,
			},
		},
		FunctionCall: FunctionCallAuto,
	})
}
