package shop

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

type themeArgs struct {
	Action *string `arg:"action"`
	Theme  *string `arg:"theme"`
}

// theme 列出、预览、购买或切换主题。主题本身在 card.Themes 中登记。
func (h *Handler) theme(c *sdk.CommandContext, a themeArgs) error {
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	u, err := s.User(c, c.User())
	if err != nil {
		return err
	}
	owned, err := s.Themes(c, u.ID)
	if err != nil {
		return err
	}
	owned = append(owned, card.DefaultTheme)

	// 1. 没有参数时列出全部主题。
	if a.Action == nil {
		return c.Reply(h.themeList(card.ThemeOrDefault(u.Theme), owned))
	}
	if a.Theme == nil {
		return chat.Notice("请带上主题编号或名称，例如 /签到主题 " + *a.Action + " 04。")
	}
	t, ok := card.FindTheme(*a.Theme)
	if !ok {
		return chat.Notice("没有这个主题。发送 /签到主题 查看全部主题。")
	}

	// 2. 执行预览、购买或切换。
	switch *a.Action {
	case "查看":
		return c.Continue(func(next *sdk.ContinuationContext) error {
			image, err := sample(t, chat.DisplayName(next), next.Config().String("bot_name")).Render(next)
			return chat.SendImage(next, "", image, err, "暂时无法生成预览，请确认渲染服务已配置。")
		})
	case "购买":
		if slices.Contains(owned, t.ID) {
			return chat.Notice("已经拥有这个主题，发送 /签到主题 切换 " + t.Code + " 使用。")
		}
		if err := h.requireWallet(c, h.themePrice); err != nil {
			return err
		}
		paid, err := h.buy(c, s, purchase{
			user: u.ID, product: "theme/" + t.ID, reason: "购买主题 " + t.Name, price: h.themePrice,
			deliver: store.GrantTheme(u.ID, t.ID),
		})
		if err != nil {
			return err
		}
		return c.Reply("已解锁并切换到主题“" + t.Name + "”。" + paid)
	case "切换":
		if !slices.Contains(owned, t.ID) {
			return chat.Notice("还没有这个主题，发送 /签到主题 购买 " + t.Code + " 解锁。")
		}
		if err := s.SetTheme(c, u.ID, t.ID); err != nil {
			return err
		}
		return c.Reply("已切换到主题“" + t.Name + "”。")
	}
	return chat.Notice("可用操作：查看、购买、切换。")
}

// themeList 列出全部主题。owned 是用户拥有的主题 ID，包含免费主题。
func (h *Handler) themeList(current card.Theme, owned []string) string {
	lines := []string{"签到主题"}
	for _, t := range card.Themes {
		state := fmt.Sprintf("价格 %d", h.themePrice)
		if t.ID == current.ID {
			state = "使用中"
		} else if slices.Contains(owned, t.ID) {
			state = "已拥有"
		}
		lines = append(lines, fmt.Sprintf("%s %s · %s", t.Code, t.Name, state))
	}
	return strings.Join(append(lines, "发送 /签到主题 查看|购买|切换 编号"), "\n")
}

// sample 是主题预览使用的示例内容。
func sample(t card.Theme, name, bot string) card.Card {
	return card.Card{
		Theme: t, Title: "主题预览", Date: t.Code + " · " + t.Name, Name: name, UserTitle: "七日同行", Signature: bot,
		Greeting: "又见面了，今天也一起把这份好运收好吧。", Note: "运势大吉 · 宜散步 · 忌熬夜",
		Coins: "+88", Balance: "1280", Affection: "+1.02", Streak: 8, Total: 31,
		Value: "31.50", Level: "亲近", Next: "距离“信赖”还需 38.50", Progress: 4, Milestone: "百日珍藏 · 还差 69 天",
	}
}
