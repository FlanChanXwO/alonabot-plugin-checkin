package checkin

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/background"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/fortune"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/greeting"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// SendCard 制作并发送 r 的签到卡，没有渲染服务时改发文字。
//
// user 是签到后的数据。image 是刚取得的背景，为空时按会话配置获取。caption 是随卡片发送的说明。
// 问候、头像和背景取不到时使用替代内容，不返回错误。
func (h *Handler) SendCard(c chat.Context, s store.Store, user store.User, r store.Record, image *background.Image, caption string) error {
	// 1. 填写不需要访问外部服务的内容。
	events := occasions(h.rules, user, r)
	view, err := compose(user, r, events)
	if err != nil {
		return err
	}
	view.Name, view.Signature = chat.DisplayName(c), c.Config().String("bot_name")
	if r.Coins > 0 {
		view.Balance = h.coins.BalanceText(c, user.ID)
	}

	// 2. 问候、头像和背景互不依赖，同时获取。
	var group sync.WaitGroup
	group.Go(func() { view.Avatar = avatar(c) })
	group.Go(func() { view.Greeting = greet(c, s, user, r, events) })
	group.Go(func() {
		if image == nil {
			image = backdrop(c, s, r)
		}
		view.Artwork, view.Credit = image.Content, image.Credit()
	})
	group.Wait()
	if c.Err() != nil {
		return c.Err()
	}

	// 3. 渲染并发送。
	content, err := view.Render(c)
	return chat.SendImage(c, caption, content, err, strings.TrimSpace(caption+"\n"+view.Text()))
}

// compose 把签到数据排成卡片内容，events 是当天的纪念日。
func compose(user store.User, r store.Record, events []occasion) (card.Card, error) {
	date, err := time.Parse(day.Layout, r.Date)
	if err != nil {
		return card.Card{}, err
	}
	luck, level := fortune.Of(user.ID, r.Date), reward.LevelOf(user.Affection)
	view := card.Card{
		Theme: card.ThemeOrDefault(user.Theme), UserTitle: user.Title,
		Title: "今日签到", Date: r.Date + " · 星期" + string([]rune("日一二三四五六")[date.Weekday()]),
		Note:    fmt.Sprintf("运势%s · 宜%s · 忌%s", luck.Level, luck.Good, luck.Bad),
		Fortune: luck.Level, BestStreak: user.BestStreak,
		Affection: "+" + reward.Points(r.Affection), Streak: r.Streak, Total: r.Total,
		Value: reward.Points(user.Affection), Level: level.Name,
		Next: reward.NextText(user.Affection), Progress: level.Progress(user.Affection),
		Milestone: reward.NextAchievement(user.Total, user.Streak, user.BestStreak),
	}
	if r.Boosted {
		view.Boost = fmt.Sprintf("×%d", reward.BoostFactor)
	}
	if len(events) > 0 {
		view.Title, view.Event = events[0].title, events[0].label
	}
	if len(events) > 1 {
		view.Badge = events[1].badge
	}
	if r.Coins > 0 {
		view.Coins = fmt.Sprintf("+%d", r.Coins)
		if r.Pending {
			view.Coins += " 待补"
		}
	}
	return view, nil
}

// greet 返回当天的问候。第一次生成后会保存，重发卡片时保持不变。
func greet(c chat.Context, s store.Store, user store.User, r store.Record, events []occasion) string {
	if r.Greeting != "" {
		return r.Greeting
	}
	var text string
	if len(events) > 0 {
		text = events[0].greeting
	} else {
		text = greeting.Write(c, c.Config(), greeting.Moment{Rank: reward.LevelOf(user.Affection).Rank})
	}
	if err := s.SaveGreeting(c, r, text); err != nil {
		slog.Warn("Could not save the greeting, a resent card may show another one", "error", err)
	}
	return text
}

// backdrop 按会话配置取得背景，取不到时返回空背景，卡片会改用主题画框。
func backdrop(c chat.Context, s store.Store, r store.Record) *background.Image {
	var image background.Image
	source, err := background.New(c, c.Config(), s, c.Session())
	if err == nil {
		image, err = source.ForCheckIn(c, r)
	}
	if err != nil {
		slog.Warn("Could not get a background, the card uses the theme frame", "error", err)
	}
	return &image
}
