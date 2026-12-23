package greeting

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// categories 是一言接口的类型参数，键与 hitokoto_categories 的选项一致。
var categories = map[string]string{
	"动画": "a", "漫画": "b", "游戏": "c", "文学": "d", "原创": "e", "网络": "f", "其他": "g", "影视": "h", "诗词": "i", "网易云": "j", "哲学": "k", "抖机灵": "l",
}

const (
	hitokotoTimeout = 5 * time.Second // 一言只是点缀，不值得让用户久等。
	maxLength       = 28              // 卡片上两行能放下的字数。
)

// hitokoto 从一言接口取句子，放得下时附上出处。categories 为空时从全部类型中随机。
type hitokoto struct {
	categories []string
}

func (h hitokoto) Greet(ctx context.Context, _ Moment) (string, error) {
	params := url.Values{"max_length": {strconv.Itoa(maxLength)}}
	for _, name := range h.categories {
		params.Add("c", categories[name])
	}
	ctx, cancel := context.WithTimeout(ctx, hitokotoTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://v1.hitokoto.cn/?"+params.Encode(), nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var body struct {
		Hitokoto string `json:"hitokoto"`
		From     string `json:"from"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("decode hitokoto response with status %d: %w", resp.StatusCode, err)
	}
	text := strings.TrimSpace(body.Hitokoto)
	if text == "" {
		return "", fmt.Errorf("hitokoto returned no text with status %d", resp.StatusCode)
	}
	if signed := text + "——" + body.From; body.From != "" && utf8.RuneCountInString(signed) <= maxLength {
		return signed, nil
	}
	return text, nil
}
