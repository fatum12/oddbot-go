// Package google реализует клиент для google custom search.
// https://developers.google.com/custom-search/v1/reference/rest/v1/cse/list?hl=ru
package google

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"context"
	"github.com/go-resty/resty/v2"
	"github.com/pkg/errors"
	"strconv"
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

func (c *Client) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	if req.Num < 1 {
		req.Num = 1
	}
	params := map[string]string{
		"cx":  c.cfg.SearchID,
		"gl":  "ru",
		"hl":  "ru",
		"num": strconv.Itoa(req.Num),
		"q":   req.Query,
	}
	if req.SearchType != "" {
		params["searchType"] = string(req.SearchType)
	}

	logger := logging.CtxLogger(ctx)
	logger.Debugf("start google search: %+v", params)

	var result SearchResponse
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParams(params).
		SetResult(&result).
		Get("")
	if err != nil {
		return result, errors.Wrap(err, "google search")
	}
	logger.Debugf("google search finished, duration: %s, code: %d, body: %s", resp.Time(), resp.StatusCode(), resp.Body())
	if !resp.IsSuccess() {
		return result, errors.Errorf("google: unexpected response code %d, body: %s", resp.StatusCode(), resp.Body())
	}
	return result, nil
}
