package gigachat

import (
	"bitbucket.org/fatum12/golibs/logging"
	"context"
	"github.com/pkg/errors"
)

type CompletionsRequest struct {
	Model    Model         `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type CompletionsResponse struct {
	Choices []Choice `json:"choices"`
}

func (c *Client) Completions(ctx context.Context, req CompletionsRequest) (*CompletionsResponse, error) {
	token, err := c.getAuthToken(ctx)
	if err != nil {
		return nil, err
	}

	if req.Model == "" {
		req.Model = ModelGigaChatLatest
	}
	result := &CompletionsResponse{}
	logger := logging.CtxLogger(ctx)
	logger.Debug("start gigachat request")
	resp, err := c.client.R().
		SetContext(ctx).
		SetAuthToken(token).
		SetBody(req).
		SetResult(result).
		Post("/chat/completions")
	if err != nil {
		return nil, errors.Wrap(err, "gigachat")
	}
	logger.Debugf("gigachat request finished, duration: %s, code: %d", resp.Time(), resp.StatusCode())
	if !resp.IsSuccess() {
		return nil, errors.Errorf("gigachat: unexpected response code %d, url %s, body: %s", resp.StatusCode(), resp.Request.URL, resp.Body())
	}

	return result, nil
}

func (c *Client) SingleCompletion(ctx context.Context, message string) (*CompletionsResponse, error) {
	return c.Completions(ctx, CompletionsRequest{
		Messages: []ChatMessage{
			{
				Role:    RoleUser,
				Content: message,
			},
		},
	})
}
