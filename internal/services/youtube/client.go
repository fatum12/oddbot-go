// Package youtube реализует клиент для youtube api.
// https://developers.google.com/youtube/v3/docs/search/list?hl=ru
package youtube

import (
	"bitbucket.org/fatum12/golibs/logging"
	"context"
	"github.com/go-resty/resty/v2"
	"github.com/google/go-querystring/query"
	"github.com/pkg/errors"
	"net/url"
	"time"
)

const baseURL = "https://youtube.googleapis.com/youtube/v3"

func VideoURL(videoID string) string {
	return "https://www.youtube.com/watch?v=" + url.QueryEscape(videoID)
}

type Client struct {
	client *resty.Client
}

func NewClient(apiKey string) *Client {
	restyClient := resty.New()
	restyClient.
		SetBaseURL(baseURL).
		SetTimeout(5*time.Second).
		SetQueryParam("key", apiKey)

	return &Client{
		client: restyClient,
	}
}

func (c *Client) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	v, err := query.Values(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	logger := logging.CtxLogger(ctx)
	logger.Debug("start youtube search: ", v.Encode())

	result := &SearchResponse{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParamsFromValues(v).
		SetResult(result).
		Get("/search")
	if err != nil {
		return nil, errors.Wrap(err, "youtube search")
	}
	logger.Debugf("youtube search finished, duration: %s, code: %d, body: %s", resp.Time(), resp.StatusCode(), resp.Body())
	if !resp.IsSuccess() {
		return nil, errors.Errorf("youtube: unexpected response code %d, body: %s", resp.StatusCode(), resp.Body())
	}
	return result, nil
}
