package card

import (
	"context"
	"fmt"
	"html/template"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/render"
)

// Calendar 是一个月的签到日历。
type Calendar struct {
	Month, AsOf string
	Checked     int
	Coins       string // 为空时隐藏金币。
	Weeks       [][]Day
	Background  []byte
	Credit      string
}

// 日历中一天的状态，同时是模板里的样式名。
const (
	Checked = "checked"
	Missed  = "missed"
	Future  = "future"
)

// Day 是日历中的一格，Number 为 0 表示不属于本月。
type Day struct {
	Number int
	State  string // Checked、Missed 或 Future。
	Today  bool
	Coins  string
}

// BackgroundURL 供模板引用背景。
func (c Calendar) BackgroundURL() template.URL { return imageURL(c.Background) }

// Render 渲染日历，没有配置渲染服务时返回错误。
func (c Calendar) Render(ctx context.Context) ([]byte, error) {
	return draw(ctx, "calendar.html", c, render.Options{ViewportWidth: 1600, ViewportHeight: 900})
}

// Text 返回与日历内容对应的文字版。
func (c Calendar) Text() string {
	if c.Checked == 0 {
		return c.Month + "还没有签到记录。"
	}
	var days []string
	for _, week := range c.Weeks {
		for _, d := range week {
			if d.State == Checked {
				days = append(days, fmt.Sprint(d.Number))
			}
		}
	}
	text := fmt.Sprintf("%s已签到 %d 天", c.Month, c.Checked)
	if c.Coins != "" {
		text += "，金币 " + c.Coins
	}
	return text + "\n" + strings.Join(days, "、") + " 日"
}
