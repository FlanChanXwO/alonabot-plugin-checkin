// Package profile 展示和修改用户的签到资料，包括状态、成就称号和生日。
package profile

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/coin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Handler 处理用户资料命令。
type Handler struct{ coins *coin.Client }

// New 创建资料功能，coins 用来显示余额。
func New(coins *coin.Client) *Handler { return &Handler{coins: coins} }

// Register 登记资料命令。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("签到状态").Description("查看自己的签到状态").Handle(h.status)
	p.Command("签到成就").Description("查看全部成就").Handle(achievements)
	p.Command("签到称号").Description("佩戴或取下称号").Handle(title)
	p.Command("签到生日").Description("设置或清除生日").Handle(birthday)
}

func loadUser(c *sdk.CommandContext) (store.Store, store.User, error) {
	s, err := store.Open(c)
	if err != nil {
		return s, store.User{}, err
	}
	u, err := s.User(c, c.User())
	return s, u, err
}

func (h *Handler) status(c *sdk.CommandContext) error {
	_, u, err := loadUser(c)
	if err != nil {
		return err
	}
	linked, err := h.coins.Linked(c)
	if err != nil {
		return err
	}
	today := day.Today()
	signed := "未签到"
	if u.LastDate == today {
		signed = "已签到"
	}
	lines := []string{
		"今日：" + signed,
		fmt.Sprintf("连续 %d 天，最长 %d 天，累计 %d 天", u.CurrentStreak(today), u.BestStreak, u.Total),
		fmt.Sprintf("好感度：%s · %s，%s", reward.Points(u.Affection), reward.LevelOf(u.Affection).Name, reward.NextText(u.Affection)),
		"加持：" + reward.BoostText(u.BoostFrom, u.BoostUntil, today),
		"主题：" + card.ThemeOrDefault(u.Theme).Name,
	}
	if u.Title != "" {
		lines = append(lines, "称号："+u.Title)
	}
	if u.Birthday != "" {
		lines = append(lines, "生日："+u.Birthday)
	}
	if linked {
		lines = append(lines, "金币余额："+h.coins.BalanceText(c, u.ID))
	}
	return c.Reply(strings.Join(lines, "\n"))
}
