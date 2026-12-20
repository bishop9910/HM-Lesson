package data

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/bishop9910/hm-lesson/backend/internal/biz"
	"github.com/bishop9910/hm-lesson/backend/pkg/wx"
)

type cloudObjects struct {
	env    string
	client *http.Client
}

func NewCloudObjects(env string) biz.ObjectReader {
	if env == "" {
		return nil
	}
	return &cloudObjects{env: env, client: &http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *cloudObjects) ReadObject(ctx context.Context, id string, limit int64) ([]byte, error) {
	payload, err := json.Marshal(map[string]interface{}{"env": c.env, "file_list": []map[string]interface{}{{"fileid": id, "max_age": 60}}})
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, wx.DefaultCloudBaseURL+"/tcb/batchdownloadfile", bytes.NewReader(payload))
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.client.Do(req)
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	defer res.Body.Close()
	var out struct {
		Code  int `json:"errcode"`
		Files []struct {
			ID     string `json:"fileid"`
			Status int    `json:"status"`
			URL    string `json:"download_url"`
		} `json:"file_list"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&out) != nil || out.Code != 0 || len(out.Files) != 1 || out.Files[0].Status != 0 || out.Files[0].ID != id {
		return nil, biz.ErrUploadUnavailable
	}
	u, err := url.Parse(out.Files[0].URL)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || !(strings.HasSuffix(u.Hostname(), ".tcb.qcloud.la") || strings.HasSuffix(u.Hostname(), ".myqcloud.com") || strings.HasSuffix(u.Hostname(), ".tcb-api.tencentcloudapi.com")) {
		return nil, biz.ErrUploadUnavailable
	}
	download, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	file, err := c.client.Do(download)
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	defer file.Body.Close()
	if file.StatusCode != 200 {
		return nil, biz.ErrUploadUnavailable
	}
	if file.ContentLength > limit {
		return nil, biz.ErrInvalidUpload
	}
	data, err := io.ReadAll(io.LimitReader(file.Body, limit+1))
	if err != nil {
		return nil, biz.ErrUploadUnavailable
	}
	if int64(len(data)) > limit {
		return nil, biz.ErrInvalidUpload
	}
	return data, nil
}
