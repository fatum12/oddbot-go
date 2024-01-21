// Package google реализует клиент для google custom search.
// https://developers.google.com/custom-search/v1/reference/rest/v1/cse/list?hl=ru
package google

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"context"
	"github.com/go-resty/resty/v2"
	"github.com/google/go-querystring/query"
	"github.com/pkg/errors"
	"time"
)

const baseURL = "https://www.googleapis.com/customsearch/v1"

type Client struct {
	cfg    config.Google
	client *resty.Client
}

func NewClient(cfg config.Google) *Client {
	restyClient := resty.New()
	restyClient.
		SetBaseURL(baseURL).
		SetTimeout(5*time.Second).
		SetQueryParam("key", cfg.SearchAPIKey)

	return &Client{
		cfg:    cfg,
		client: restyClient,
	}
}

func (c *Client) Search(ctx context.Context, req *SearchRequest) (*SearchResponse, error) {
	q, err := query.Values(req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	q.Set("cx", c.cfg.SearchID)
	q.Set("gl", "ru")
	q.Set("hl", "ru")

	logger := logging.CtxLogger(ctx)
	logger.Debug("start google search: ", q.Encode())

	result := &SearchResponse{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParamsFromValues(q).
		SetResult(result).
		Get("")
	if err != nil {
		return nil, errors.Wrap(err, "google search")
	}
	logger.Debugf("google search finished, duration: %s, code: %d, body: %s", resp.Time(), resp.StatusCode(), resp.Body())
	if !resp.IsSuccess() {
		return nil, errors.Errorf("google: unexpected response code %d, body: %s", resp.StatusCode(), resp.Body())
	}
	return result, nil
}
