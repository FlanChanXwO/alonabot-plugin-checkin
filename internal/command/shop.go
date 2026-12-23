package command

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// boosts 是加持的天数和价格。
var boosts = []struct{ days, price int64 }{{1, 200}, {3, 500}, {7, 1000}}

const (
	noWallet = notice("商店需要安装并启用钱包插件。")
	// 订单保留原交易号，重新购买时由钱包判断是否已经扣过款。
	unconfirmed = notice("钱包没有确认这笔付款，暂未发货。稍后重新购买会继续这一笔，不会重复扣款。")
)

// buy 扣款并发货。同一商品没有完成的订单会继续使用原来的交易号和价格。
func buy(ctx context.Context, s store.Store, user, product, reason string, price int64, deliver store.Delivery) (string, error) {
	// 1. 扣款前保存订单，回执丢失后仍能找到这笔交易。
	order, err := s.PlaceOrder(ctx, user, product, price)
	if err != nil {
		return "", err
	}

	// 2. 只有钱包明确拒绝才取消订单，结果未知时保留。
	paid := ""
	if order.Price > 0 {
		r, err := wallet.Debit.Call(ctx, wallet.Transaction{User: user, Key: order.Key, Amount: order.Price, Reason: reason})
		if err != nil {
			slog.Warn("The wallet did not confirm a purchase, the order stays open", "product", product, "error", err)
			return "", unconfirmed
		}
		if !r.Applied {
			if err := s.CancelOrder(ctx, order); err != nil {
				return "", err
			}
			return "", notice(fmt.Sprintf("余额不足：需要 %d %s，现有 %d。", order.Price, r.Currency, r.Balance))
		}
		paid = fmt.Sprintf("已消费 %d %s，余额 %d。", order.Price, r.Currency, r.Balance)
	}

	// 3. 关闭订单和发货在同一事务内完成。
	return paid, s.Complete(ctx, order, deliver)
}

// requireWallet 允许免费商品在没有钱包时使用。
func (h *Handler) requireWallet(ctx context.Context, price int64) error {
	if price == 0 {
		return nil
	}
	links, err := h.links(ctx)
	if err == nil && !links.Wallet {
		return noWallet
	}
	return err
}

type shopArgs struct {
	Item *string `arg:"item"`
	Days int64   `arg:"days" default:"0"`
}

func (h *Handler) shop(c *sdk.CommandContext, a shopArgs) error {
	if a.Item == nil {
		lines := []string{fmt.Sprintf("签到商店\n加持期间签到获得的好感度翻 %d 倍：", reward.BoostFactor)}
		for _, b := range boosts {
			lines = append(lines, fmt.Sprintf("/签到商店 加持 %d · 价格 %d", b.days, b.price))
		}
		return c.Reply(strings.Join(append(lines,
			fmt.Sprintf("主题永久解锁：/签到主题 · 价格 %d", h.themePrice),
			fmt.Sprintf("更换今天的背景：/刷新背景 · 价格 %d", h.refreshPrice)), "\n"))
	}
	if *a.Item != "加持" {
		return notice("没有这件商品。发送 /签到商店 查看全部商品。")
	}
	i := slices.IndexFunc(boosts, func(b struct{ days, price int64 }) bool { return b.days == a.Days })
	if i < 0 {
		return notice("加持可选 1、3、7 天，例如 /签到商店 加持 3。")
	}
	if err := h.requireWallet(c, boosts[i].price); err != nil {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	day := today()
	paid, err := buy(c, s, c.User(), fmt.Sprintf("boost/%d", a.Days), fmt.Sprintf("购买 %d 天加持", a.Days), boosts[i].price,
		store.GrantBoost(c.User(), day, int(a.Days)))
	if err != nil {
		return err
	}
	u, err := s.User(c, c.User())
	if err != nil {
		return err
	}
	return c.Reply("加持：" + boostStatus(u, day) + "。" + paid)
}

type themeArgs struct {
	Action *string `arg:"action"`
	Theme  *string `arg:"theme"`
}

func (h *Handler) theme(c *sdk.CommandContext, a themeArgs) error {
	s, u, err := loadUser(c)
	if err != nil {
		return err
	}
	owned, err := s.Themes(c, u.ID)
	if err != nil {
		return err
	}
	owned = append(owned, card.DefaultTheme)
	if u.Theme == "" {
		u.Theme = card.DefaultTheme
	}

	// 1. 没有参数时列出全部主题。
	if a.Action == nil {
		lines := []string{"签到主题"}
		for _, t := range card.Themes {
			state := fmt.Sprintf("价格 %d", h.themePrice)
			if t.ID == u.Theme {
				state = "使用中"
			} else if slices.Contains(owned, t.ID) {
				state = "已拥有"
			}
			lines = append(lines, fmt.Sprintf("%s %s · %s", t.Code, t.Name, state))
		}
		return c.Reply(strings.Join(append(lines, "发送 /签到主题 查看|购买|切换 编号"), "\n"))
	}
	if a.Theme == nil {
		return notice("请带上主题编号或名称，例如 /签到主题 " + *a.Action + " 04。")
	}
	t, ok := card.FindTheme(*a.Theme)
	if !ok {
		return notice("没有这个主题。发送 /签到主题 查看全部主题。")
	}

	// 2. 执行预览、购买或切换。
	switch *a.Action {
	case "查看":
		return c.Continue(func(next *sdk.ContinuationContext) error {
			image, err := sample(t, displayName(next), next.Config().String("bot_name")).Render(next)
			return sendImage(next, "", image, err, "暂时无法生成预览，请确认渲染服务已配置。")
		})
	case "购买":
		if slices.Contains(owned, t.ID) {
			return notice("已经拥有这个主题，发送 /签到主题 切换 " + t.Code + " 使用。")
		}
		if err := h.requireWallet(c, h.themePrice); err != nil {
			return err
		}
		paid, err := buy(c, s, u.ID, "theme/"+t.ID, "购买主题 "+t.Name, h.themePrice, store.GrantTheme(u.ID, t.ID))
		if err != nil {
			return err
		}
		return c.Reply("已解锁并切换到主题“" + t.Name + "”。" + paid)
	case "切换":
		if !slices.Contains(owned, t.ID) {
			return notice("还没有这个主题，发送 /签到主题 购买 " + t.Code + " 解锁。")
		}
		if err := s.SetTheme(c, u.ID, t.ID); err != nil {
			return err
		}
		return c.Reply("已切换到主题“" + t.Name + "”。")
	}
	return notice("可用操作：查看、购买、切换。")
}

func sample(t card.Theme, name, bot string) card.Card {
	return card.Card{
		Theme: t, Title: "主题预览", Date: t.Code + " · " + t.Name, Name: name, UserTitle: "七日同行", Signature: bot,
		Greeting: "又见面了，今天也一起把这份好运收好吧。", Note: "运势大吉 · 宜散步 · 忌熬夜",
		Coins: "+88", Balance: "1280", Affection: "+1.02", Streak: 8, Total: 31,
		Value: "31.50", Level: "亲近", Next: "距离“信赖”还需 38.50", Progress: 4, Milestone: "百日珍藏 · 还差 69 天",
	}
}

func (h *Handler) refresh(c *sdk.CommandContext) error {
	s, u, err := loadUser(c)
	if err != nil {
		return err
	}
	r, ok, err := s.Record(c, u.ID, today())
	if err != nil {
		return err
	}
	if !ok {
		return notice("今天还没有签到，先发送 /签到 吧。")
	}
	links, err := h.links(c)
	if err != nil {
		return err
	}
	if !links.Pixiv || c.Config().String("background_mode") != "pixiv" {
		return notice("这个会话没有使用在线背景，不能刷新。")
	}
	return c.Continue(func(next *sdk.ContinuationContext) error {
		return answer(next, h.replaceBackground(next, s, u, r, links))
	})
}

// replaceBackground 找到新图后才扣款，没有钱包时免费。
func (h *Handler) replaceBackground(c chat, s store.Store, u store.User, r store.Record, links link.Links) error {
	var current []string
	if r.Background != nil {
		current = append(current, r.Background.PID)
	}
	ref, data, err := pickBackground(c, s, current...)
	if err != nil {
		if e, ok := errors.AsType[*errcode.Error](err); ok && e.Code == errcode.NotFound {
			return notice("没有找到新的背景，未扣费。")
		}
		return err
	}
	r.Background = ref
	paid := ""
	if links.Wallet && h.refreshPrice > 0 {
		paid, err = buy(c, s, u.ID, "background", "刷新签到背景", h.refreshPrice, store.GrantBackground(r))
	} else {
		err = s.SaveBackground(c, r)
	}
	if err != nil {
		if e := s.ReleaseBackground(c, c.Session(), ref.PID); e != nil {
			slog.Warn("Could not release an unused background", "error", e)
		}
		return err
	}
	return h.sendCard(c, s, u, r, links, data, "已更换背景。"+paid)
}
