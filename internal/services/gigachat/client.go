// Package gigachat реализует клиент для GigaChat API.
// https://developers.sber.ru/docs/ru/gigachat/api/reference
package gigachat

import (
	"bitbucket.org/fatum12/golibs/logging"
	"bitbucket.org/fatum12/oddbot-go/internal/config"
	"context"
	"crypto/tls"
	"github.com/go-resty/resty/v2"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"net/url"
	"sync"
	"time"
)

const (
	baseURL = "https://gigachat.devices.sberbank.ru/api/v1"
	authURL = "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"
)

type Client struct {
	cfg    config.GigaChat
	client *resty.Client

	tokenMutex   sync.Mutex
	token        string
	tokenExpTime time.Time
}

func NewClient(cfg config.GigaChat) *Client {
	restyClient := resty.New()
	restyClient.
		SetBaseURL(baseURL).
		SetTimeout(60 * time.Second).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: true})

	return &Client{
		cfg:    cfg,
		client: restyClient,
	}
}

type authResponse struct {
	AccessToken string `json:"access_token"` // Сгенерированный токен доступа
	ExpiresAt   int64  `json:"expires_at"`   // Unix-время завершения действия токена доступа в миллисекундах
}

// https://developers.sber.ru/docs/ru/gigachat/api/authorization
func (c *Client) getAuthToken(ctx context.Context) (string, error) {
	c.tokenMutex.Lock()
	defer c.tokenMutex.Unlock()

	if c.token != "" && c.tokenExpTime.After(time.Now()) {
		return c.token, nil
	}

	// получаем новый токен
	var result authResponse
	req := make(url.Values)
	req.Set("scope", "GIGACHAT_API_PERS")
	logger := logging.CtxLogger(ctx)
	logger.Debug("start gigachat auth")
	resp, err := c.client.R().
		SetContext(ctx).
		SetBasicAuth(c.cfg.ClientID, c.cfg.Secret).
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetHeader("RqUID", uuid.NewString()).
		SetBody(req.Encode()).
		SetResult(&result).
		Post(authURL)
	if err != nil {
		return "", errors.Wrap(err, "gigachat auth")
	}
	logger.Debugf("gigachat auth finished, duration: %s, code: %d", resp.Time(), resp.StatusCode())
	if !resp.IsSuccess() {
		return "", errors.Errorf("gigachat auth: unexpected response code %d, body: %s", resp.StatusCode(), resp.Body())
	}

	if result.AccessToken == "" {
		return "", errors.New("gigachat auth: empty access token in response")
	}
	if result.ExpiresAt <= 0 {
		return "", errors.New("gigachat auth: empty expires at in response")
	}
	expTime := time.UnixMilli(result.ExpiresAt).Add(-time.Minute)
	logger.Debug("gigachat token exp time: ", expTime)
	c.token = result.AccessToken
	c.tokenExpTime = expTime
	return c.token, nil
}

func (c *Client) sendRequest(ctx context.Context, method, uri string, body, result any) (*resty.Response, error) {
	req := c.client.R().
		SetContext(ctx)
	if body != nil {
		req.SetBody(body)
	}
	if result != nil {
		req.SetResult(result)
	}

	req, err := c.withAuthToken(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.handleRequest(ctx, method, uri, req)
}

func (c *Client) withAuthToken(ctx context.Context, req *resty.Request) (*resty.Request, error) {
	token, err := c.getAuthToken(ctx)
	if err != nil {
		return nil, err
	}
	return req.SetAuthToken(token), nil
}

func (c *Client) handleRequest(ctx context.Context, method, uri string, req *resty.Request) (*resty.Response, error) {
	logger := logging.CtxLogger(ctx)

	logger.Info("start gigachat request ", method, " ", uri)
	resp, err := req.Execute(method, uri)
	if err != nil {
		return nil, errors.Wrap(err, "gigachat")
	}
	logger.Infof("gigachat request finished, duration: %s, code: %d", resp.Time(), resp.StatusCode())
	if !resp.IsSuccess() {
		return nil, errors.Errorf("gigachat: unexpected response code %d, url %s, body: %s", resp.StatusCode(), resp.Request.URL, resp.Body())
	}
	return resp, nil
}
