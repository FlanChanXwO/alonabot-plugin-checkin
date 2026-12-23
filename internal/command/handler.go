// Package command 处理签到插件的聊天命令。
package command

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// beijing 决定每天从何时开始，与部署机器的时区无关。
var beijing = time.FixedZone("CST", 8*60*60)

func now() time.Time { return time.Now().In(beijing) }

func today() string { return now().Format(store.DateLayout) }

// Handler 保存启动时读取的全局规则。
type Handler struct {
	rules                    reward.Rules
	wallet                   bool
	themePrice, refreshPrice int64
}

// Load 读取并校验全局配置。
func (h *Handler) Load(c config.Config) (err error) {
	h.wallet = c.Bool("wallet_enabled")
	h.themePrice, h.refreshPrice = c.Int("theme_price"), c.Int("background_refresh_price")
	if h.themePrice < 0 || h.refreshPrice < 0 {
		return errors.New("prices must not be negative")
	}
	h.rules, err = reward.Load(c)
	return err
}

// chat 是各类处理上下文共有的会话能力。
type chat interface {
	context.Context
	User() string
	Session() string
	AdapterID() string
	Event() *message.Event
	Config() config.Config
	Reply(string, ...message.Segment) error
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// starter 还能在处理结束后继续执行，用于取图和渲染这类可能超过普通期限的步骤。
type starter interface {
	chat
	Continue(func(*sdk.ContinuationContext) error) error
}

// notice 是直接展示给用户的失败原因。
type notice string

func (n notice) Error() string { return string(n) }

// answer 把 notice 作为回复发出，其他错误交给框架处理。
func answer(c chat, err error) error {
	if n, ok := errors.AsType[notice](err); ok {
		return c.Reply(string(n))
	}
	return err
}

// Register 登记全部命令。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("签到").Description("Check in for today").Handle(func(c *sdk.CommandContext) error { return h.checkIn(c) })
	p.FullMatch("签到").Handle(func(c *sdk.MessageContext) error { return h.checkIn(c) })
	p.Command("签到状态").Description("Show your check-in status").Handle(h.status)
	p.Command("签到成就").Description("List achievements").Handle(h.achievements)
	p.Command("签到称号").Description("Wear or remove a title").Handle(h.title)
	p.Command("签到生日").Description("Set or clear your birthday").Handle(h.birthday)
	p.Command("签到日历").Description("Show your check-in calendar for a month").Handle(h.calendar)
	p.Command("签到排行").Description("Show the ranking of this chat").Handle(h.ranking)
	p.Command("签到商店").Description("Browse the shop or buy a boost").Handle(func(c *sdk.CommandContext, a shopArgs) error {
		return answer(c, h.shop(c, a))
	})
	p.Command("签到主题").Description("Preview, buy or switch card themes").Handle(func(c *sdk.CommandContext, a themeArgs) error {
		return answer(c, h.theme(c, a))
	})
	p.Command("刷新背景").Description("Replace the background of today's card").Handle(func(c *sdk.CommandContext) error {
		return answer(c, h.refresh(c))
	})
	p.Command("今日运势").Description("Show your fortune for today").Handle(h.fortune)
	p.Every("pay-pending", time.Hour).Handle(h.payPending)
}

// links 返回可用的联动，钱包联动可由管理员关闭。
func (h *Handler) links(ctx context.Context) (link.Links, error) {
	l, err := link.Discover(ctx)
	l.Wallet = l.Wallet && h.wallet
	return l, err
}

// payPending 定时补发所有未确认的签到金币，让钱包恢复后不必等用户再次签到。
func (h *Handler) payPending(c *sdk.TaskContext) error {
	links, err := h.links(c)
	if err != nil || !links.Wallet {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	return pay(c, s, "")
}

// pay 发放未确认的签到金币，user 为空时处理所有用户。交易号固定，重复调用不会多发。
func pay(ctx context.Context, s store.Store, user string) error {
	records, err := s.Pending(ctx, user)
	if err != nil {
		return err
	}
	for _, r := range records {
		if _, err := wallet.Credit.Call(ctx, wallet.Transaction{User: r.User, Key: r.CoinKey(), Amount: r.Coins, Reason: r.Date + " 签到"}); err != nil {
			slog.Warn("The wallet did not confirm check-in coins, they stay pending", "date", r.Date, "error", err)
			continue
		}
		if err := s.Paid(ctx, r); err != nil {
			return err
		}
	}
	return nil
}

// sendImage 发送图片。渲染或上传失败时改发文字，渲染服务未配置属于正常用法，不记警告。
func sendImage(c chat, caption string, image []byte, err error, fallback string) error {
	var segment message.ImageSegment
	if err == nil {
		segment, err = media.Image(c, image)
	}
	if err != nil {
		if c.Err() != nil {
			return c.Err()
		}
		if e, ok := errors.AsType[*errcode.Error](err); !ok || e.Code != errcode.FailedPrecondition {
			slog.Warn("Could not produce the image, sending text instead", "error", err)
		}
		return c.Reply(fallback)
	}
	chain := message.Chain{segment}
	if caption != "" {
		chain = message.Chain{message.Text(caption), segment}
	}
	_, err = c.Send(chain)
	return err
}
