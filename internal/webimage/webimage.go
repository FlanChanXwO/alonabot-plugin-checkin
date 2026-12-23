// Package webimage 下载卡片使用的网络图片。
package webimage

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

// timeout 避免一张取不到的图片耗尽整张卡片的处理时间。
const timeout = 10 * time.Second

// Download 下载一张图片，响应不是图片时返回错误。
func Download(ctx context.Context, address string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	content, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(http.DetectContentType(content), "image/") {
		return nil, errors.New("server did not return an image: " + resp.Status)
	}
	return content, nil
}
