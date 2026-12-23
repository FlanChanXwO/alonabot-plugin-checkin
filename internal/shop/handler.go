// Package shop 出售好感度加持、签到主题和刷新背景的机会。
//
// 所有购买都由 purchase 描述，经 buy 扣款发货，因此中断后重新购买不会重复扣款。
package shop

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/checkin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/coin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Handler 处理商店、主题和刷新背景命令。
type Handler struct {
	coins                    *coin.Client
	checkins                 *checkin.Handler
	themePrice, refreshPrice int64 // 由 Load 写入，之后只读。
}

// New 创建商店功能。checkins 用来在更换背景后重发签到卡。
func New(coins *coin.Client, checkins *checkin.Handler) *Handler {
	return &Handler{coins: coins, checkins: checkins}
}

// Load 读取并校验价格，在插件启动时调用。
func (h *Handler) Load(cfg config.Config) error {
	h.themePrice, h.refreshPrice = cfg.Int("theme_price"), cfg.Int("background_refresh_price")
	if h.themePrice < 0 || h.refreshPrice < 0 {
		return errors.New("prices must not be negative")
	}
	return nil
}

// Register 登记商店命令。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("签到商店").Description("查看商店或购买加持").Handle(func(c *sdk.CommandContext, a shopArgs) error {
		return chat.Answer(c, h.shop(c, a))
	})
	p.Command("签到主题").Description("预览、购买或切换签到卡主题").Handle(func(c *sdk.CommandContext, a themeArgs) error {
		return chat.Answer(c, h.theme(c, a))
	})
	p.Command("刷新背景").Description("更换今天签到卡的背景").Handle(func(c *sdk.CommandContext) error {
		return chat.Answer(c, h.refresh(c))
	})
}

type shopArgs struct {
	Item   *string `arg:"item"`
	Amount int64   `arg:"amount" default:"0"`
}

// shop 没有参数时列出全部商品，否则购买 products 中的一种。
func (h *Handler) shop(c *sdk.CommandContext, a shopArgs) error {
	if a.Item == nil {
		lines := []string{"签到商店"}
		for _, item := range products {
			lines = append(lines, item.listing()...)
		}
		return c.Reply(strings.Join(append(lines,
			fmt.Sprintf("主题永久解锁：/签到主题 · 价格 %d", h.themePrice),
			fmt.Sprintf("更换今天的背景：/刷新背景 · 价格 %d", h.refreshPrice)), "\n"))
	}
	item, ok := findProduct(*a.Item)
	if !ok {
		return chat.Notice("没有这件商品。发送 /签到商店 查看全部商品。")
	}
	today := day.Today()
	order, err := item.quote(c.User(), today, a.Amount)
	if err != nil {
		return err
	}
	if err := h.requireWallet(c, order.price); err != nil {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	paid, err := h.buy(c, s, order)
	if err != nil {
		return err
	}
	u, err := s.User(c, c.User())
	if err != nil {
		return err
	}
	return c.Reply(item.result(u, today) + "。" + paid)
}

// requireWallet 在没有钱包时拒绝付费商品，免费商品不需要钱包。
func (h *Handler) requireWallet(ctx context.Context, price int64) error {
	if price == 0 {
		return nil
	}
	linked, err := h.coins.Linked(ctx)
	if err == nil && !linked {
		return chat.Notice("商店需要安装并启用钱包插件。")
	}
	return err
}
