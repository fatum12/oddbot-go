package gigachat

import (
	"context"
	"github.com/go-resty/resty/v2"
	"io"
	"net/http"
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

type UploadFileRequest struct {
	File     io.Reader
	FileName string
	Purpose  FilePurpose
}

type UploadFileResponse struct {
	ID string `json:"id"`
}

func (c *Client) UploadFile(ctx context.Context, req *UploadFileRequest) (*UploadFileResponse, error) {
	res := &UploadFileResponse{}
	r := c.client.R().
		SetContext(ctx).
		SetHeader("Content-Type", "multipart/form-data").
		SetHeader("Accept", "application/json").
		SetFileReader("file", req.FileName, req.File).
		SetFormData(map[string]string{
			"purpose": string(req.Purpose),
		}).
		SetResult(res)
	r, err := c.withAuthToken(ctx, r)
	if err != nil {
		return nil, err
	}
	_, err = c.handleRequest(ctx, http.MethodPost, "/files", r)
	if err != nil {
		return nil, err
	}
	return res, nil
}
