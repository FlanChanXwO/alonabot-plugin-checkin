// Package checkin 处理每日签到：结算奖励、发放金币、制作并发送签到卡。
package checkin

import (
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/coin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Handler 处理签到，也为更换背景等功能重新制作当天的签到卡。
type Handler struct {
	coins *coin.Client
	rules reward.Rules // 由 Load 写入，之后只读。
}

// New 创建签到功能。coins 的配置由调用方在启动时读取。
func New(coins *coin.Client) *Handler { return &Handler{coins: coins} }

// Load 读取并校验奖励规则，在插件启动时调用。
func (h *Handler) Load(cfg config.Config) (err error) {
	h.rules, err = reward.Load(cfg)
	return err
}

// Register 登记签到命令和补发金币的任务。
func (h *Handler) Register(p *sdk.Plugin) {
	p.Command("签到").Description("签到并领取今天的签到卡").Handle(func(c *sdk.CommandContext) error { return h.checkIn(c) })
	p.FullMatch("签到").Handle(func(c *sdk.MessageContext) error { return h.checkIn(c) })
	p.Every("pay-pending", time.Hour).Handle(h.payPending)
}

// checkIn 先结算奖励再制作卡片，因此取图和渲染失败不影响奖励。
func (h *Handler) checkIn(c chat.Starter) error {
	linked, err := h.coins.Linked(c)
	if err != nil {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}

	// 1. 结算当天的签到，重复签到会取回原来的记录。
	visit := store.Visit{User: c.User(), Name: chat.DisplayName(c), Session: c.Session(), At: day.Now()}
	user, record, created, err := s.CheckIn(c, visit, settle(h.rules, visit, linked))
	if err != nil {
		return err
	}

	// 2. 发放金币，包括之前没有得到钱包确认的部分，再读取最新的发放状态。
	if linked {
		if err := pay(c, s, h.coins, user.ID); err != nil {
			return err
		}
		if record, _, err = s.Record(c, user.ID, record.Date); err != nil {
			return err
		}
	}

	// 3. 取图和渲染放进延续，避免超过普通处理期限。
	caption := ""
	if !created {
		caption = "今天已经签到过了，这是今天的签到卡。"
	}
	return c.Continue(func(next *sdk.ContinuationContext) error {
		return h.SendCard(next, s, user, record, nil, caption)
	})
}

// payPending 定时补发所有未确认的签到金币，让钱包恢复后不必等用户再次签到。
func (h *Handler) payPending(c *sdk.TaskContext) error {
	linked, err := h.coins.Linked(c)
	if err != nil || !linked {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	return pay(c, s, h.coins, "")
}
