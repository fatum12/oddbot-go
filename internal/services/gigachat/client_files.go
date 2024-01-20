package gigachat

import (
	"context"
	"github.com/go-resty/resty/v2"
	"net/url"
)

func (c *Client) GetFileContent(ctx context.Context, fileID string) ([]byte, error) {
	fileID = url.QueryEscape(fileID)
	resp, err := c.sendRequest(ctx, resty.MethodGet, "/files/"+fileID+"/content", nil, nil)
	if err != nil {
		return nil, err
	}
	return resp.Body(), nil
}
