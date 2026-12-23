// Package card 把签到结果和日历渲染成图片。
package card

import (
	"context"
	"embed"
	"encoding/base64"
	"html/template"
	"net/http"

	"github.com/AlonaBot/AlonaBot/sdk/render"
)

//go:embed card.html calendar.html
var pages embed.FS

var templates = template.Must(template.ParseFS(pages, "*.html"))

// Card 是签到卡的内容，图片为空时使用占位样式。
type Card struct {
	Theme              Theme
	Title, Date        string
	Badge              string
	Name, UserTitle    string
	Avatar             []byte
	Event, Greeting    string
	Note, Signature    string
	Coins, Balance     string // Coins 为空时隐藏所有金币信息。
	Fortune            string // 隐藏金币时填补空位。
	BestStreak         int64
	Affection, Boost   string
	Streak, Total      int64
	Value, Level, Next string
	Progress           int64
	Milestone          string
	Artwork            []byte
	Credit             string
}

// Initial 返回没有头像时显示的昵称首字。
func (c Card) Initial() string {
	for _, r := range c.Name {
		return string(r)
	}
	return "?"
}

// Calendar 是一个月的签到日历。
type Calendar struct {
	Month, AsOf string
	Checked     int
	Coins       string // 为空时隐藏金币。
	Weeks       [][]Day
	Background  []byte
	Credit      string
}

// Day 是日历中的一格，Number 为 0 表示不属于本月。
type Day struct {
	Number int
	State  string // checked、missed 或 future。
	Today  bool
	Coins  string
}

// Image 把图片内容编码为 data URI，供模板直接引用。
func Image(data []byte) template.URL {
	return template.URL("data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data))
}

func (c Card) AvatarURL() template.URL  { return Image(c.Avatar) }
func (c Card) ArtworkURL() template.URL { return Image(c.Artwork) }

func (c Calendar) BackgroundURL() template.URL { return Image(c.Background) }

// Render 渲染签到卡。
func (c Card) Render(ctx context.Context) ([]byte, error) {
	return draw(ctx, "card.html", c, render.Options{ViewportWidth: 960, ViewportHeight: 540, DeviceScaleFactor: 1.5})
}

// Render 渲染日历。
func (c Calendar) Render(ctx context.Context) ([]byte, error) {
	return draw(ctx, "calendar.html", c, render.Options{ViewportWidth: 1600, ViewportHeight: 900})
}

func draw(ctx context.Context, page string, data any, options render.Options) ([]byte, error) {
	options.ViewportOnly, options.Format = true, render.JPEG
	result, err := render.Image(ctx, render.Request{
		Template: templates.Lookup(page), Data: data, Assets: assets,
		Engine:  render.Chromium, // Blitz 不会把样式表应用到内联 SVG，四季插画会变成黑色。
		Options: options,
	})
	return result.ImageBytes, err
}
