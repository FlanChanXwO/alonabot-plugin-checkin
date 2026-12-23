// Package greeting 选择签到卡上的问候语。
package greeting

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// 问候按好感度分为三档，依次对应陌生及以下、熟悉与亲近、信赖与挚友。
var normal = [3][]string{
	{"签到已经记下了，愿你今天一切顺利。", "今日的记录完成了，请按自己的步调前进。", "奖励已收好，祝你度过平稳的一天。"},
	{"又见面了，今天也一起把这份好运收好吧。", "签到完成，我已经开始期待明天再见了。", "今天的奖励准备好了，记得带着好心情出发。"},
	{"你如约而来，今天也成了值得珍藏的一页。", "能把今天与你一起记下，是只属于我们的纪念。", "欢迎回来，我一直为你留着今天的位置。"},
}

var birthday = [3]string{
	"生日快乐，愿今天的好运安稳陪着你。",
	"生日快乐，很高兴能陪你记下今天。",
	"生日快乐，与你相遇是今天最珍贵的礼物。",
}

var milestone = [3]string{
	"%s，今天的签到已经为你记下。",
	"%s，很高兴今天也能在这里见到你。",
	"%s，能与你一起记住就是最好的礼物。",
}

func tier(rank int) int {
	switch {
	case rank >= 3:
		return 2
	case rank >= 1:
		return 1
	}
	return 0
}

// Normal 随机返回一句日常问候，rank 是关系等级。
func Normal(rank int) string {
	options := normal[tier(rank)]
	return options[rand.IntN(len(options))]
}

// Birthday 返回生日祝福。
func Birthday(rank int) string { return birthday[tier(rank)] }

// Milestone 返回纪念日问候，event 如“累计签到 100 天”。
func Milestone(rank int, event string) string { return fmt.Sprintf(milestone[tier(rank)], event) }

var categories = map[string]string{
	"动画": "a", "漫画": "b", "游戏": "c", "文学": "d", "原创": "e", "网络": "f", "其他": "g", "影视": "h", "诗词": "i", "网易云": "j", "哲学": "k", "抖机灵": "l",
}

const (
	hitokotoTimeout = 5 * time.Second
	maxLength       = 28 // 卡片上两行能放下的字数。
)

// Hitokoto 获取一言，放得下时附上出处。types 为空时从全部类型中随机。
func Hitokoto(ctx context.Context, types []string) (string, error) {
	params := url.Values{"max_length": {strconv.Itoa(maxLength)}}
	for _, t := range types {
		params.Add("c", categories[t])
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
