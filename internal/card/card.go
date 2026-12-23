// Package card 把签到结果和日历渲染成图片，并提供没有渲染服务时使用的文字版。
//
// 字段都是已经排好格式的展示内容，奖励怎么算由调用方决定。
package card

import (
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk/render"
)

//go:embed card.html calendar.html
var pages embed.FS

var templates = template.Must(template.ParseFS(pages, "*.html"))

// Card 是签到卡的内容。
type Card struct {
	Theme              Theme
	Title, Date        string
	Badge              string // 角标，展示第二件值得纪念的事。
	Name, UserTitle    string // UserTitle 是佩戴的称号。
	Avatar             []byte // 为空时显示昵称首字。
	Event, Greeting    string // Event 是当天最值得纪念的事。
	Note, Signature    string // Signature 是机器人署名。
	Coins, Balance     string // Coins 为空时隐藏所有金币信息。
	Fortune            string // 隐藏金币时填补空位。
	BestStreak         int64
	Affection, Boost   string // 本次获得的好感度和加持倍数。
	Streak, Total      int64
	Value, Level, Next string // 当前好感度、关系和到下一档的差距。
	Progress           int64  // 当前关系内的进度，0 到 100。
	Milestone          string // 下一个成就。
	Artwork            []byte // 背景，为空时画框显示主题占位文字。
	Credit             string // 背景作品的署名。
}

// Initial 返回没有头像时显示的昵称首字。
func (c Card) Initial() string {
	for _, r := range c.Name {
		return string(r)
	}
	return "?"
}

// imageURL 把图片内容编码为 data URI，供模板直接引用。
func imageURL(data []byte) template.URL {
	return template.URL("data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data))
}

// AvatarURL 供模板引用头像。
func (c Card) AvatarURL() template.URL { return imageURL(c.Avatar) }

// ArtworkURL 供模板引用背景。
func (c Card) ArtworkURL() template.URL { return imageURL(c.Artwork) }

// Render 渲染签到卡，没有配置渲染服务时返回错误。
func (c Card) Render(ctx context.Context) ([]byte, error) {
	return draw(ctx, "card.html", c, render.Options{ViewportWidth: 960, ViewportHeight: 540, DeviceScaleFactor: 1.5})
}

// Text 返回与卡片内容对应的文字版。
func (c Card) Text() string {
	lines := []string{c.Title + " · " + c.Date, c.Greeting}
	if c.Event != "" {
		lines = append(lines, c.Event)
	}
	gain := "好感度 " + c.Affection
	if c.Boost != "" {
		gain += "（" + c.Boost + " 加持）"
	}
	if c.Coins != "" {
		gain = fmt.Sprintf("金币 %s（余额 %s），", c.Coins, c.Balance) + gain
	}
	return strings.Join(append(lines, gain,
		fmt.Sprintf("连续 %d 天，累计 %d 天", c.Streak, c.Total),
		fmt.Sprintf("好感度 %s · %s，%s", c.Value, c.Level, c.Next),
		"下一成就："+c.Milestone,
		c.Note), "\n")
}

// draw 用 Chromium 渲染 page，输出 JPEG。
func draw(ctx context.Context, page string, data any, options render.Options) ([]byte, error) {
	options.ViewportOnly, options.Format = true, render.JPEG
	result, err := render.Image(ctx, render.Request{
		Template: templates.Lookup(page), Data: data, Assets: assets,
		Engine:  render.Chromium, // Blitz 不会把样式表应用到内联 SVG，四季插画会变成黑色。
		Options: options,
	})
	return result.ImageBytes, err
}
