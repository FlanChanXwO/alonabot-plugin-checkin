package shop

import (
	"errors"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/background"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// refresh 更换当天签到卡的背景，只对能换图的背景来源开放。
func (h *Handler) refresh(c *sdk.CommandContext) error {
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	u, err := s.User(c, c.User())
	if err != nil {
		return err
	}
	r, ok, err := s.Record(c, u.ID, day.Today())
	if err != nil {
		return err
	}
	if !ok {
		return chat.Notice("今天还没有签到，先发送 /签到 吧。")
	}
	source, err := background.New(c, c.Config(), s, c.Session())
	if err != nil {
		return err
	}
	replacer, ok := source.(background.Replacer)
	if !ok {
		return chat.Notice("这个会话没有使用在线背景，不能刷新。")
	}
	return c.Continue(func(next *sdk.ContinuationContext) error {
		return chat.Answer(next, h.replaceBackground(next, s, replacer, u, r))
	})
}

// replaceBackground 找到新图后才扣款，没有钱包时免费。没有付款时放弃选中的图。
func (h *Handler) replaceBackground(c chat.Context, s store.Store, source background.Replacer, u store.User, r store.Record) error {
	// 1. 选一张新图，此时还没有保存。
	image, err := source.Next(c, r)
	if err != nil {
		if e, ok := errors.AsType[*errcode.Error](err); ok && e.Code == errcode.NotFound {
			return chat.Notice("没有找到新的背景，未扣费。")
		}
		return err
	}
	r.Background = image.Artwork

	// 2. 付款和保存新图在同一笔购买中完成。免费时不建订单，避免误续以前没有完成的付款。
	paid := ""
	linked, err := h.coins.Linked(c)
	switch {
	case err != nil:
	case linked && h.refreshPrice > 0:
		paid, err = h.buy(c, s, purchase{
			user: u.ID, product: "background", reason: "刷新签到背景", price: h.refreshPrice, deliver: store.GrantBackground(r),
		})
	default:
		err = s.SaveBackground(c, r)
	}
	if err != nil {
		if e := source.Release(c, image); e != nil {
			slog.Warn("Could not release an unused background", "error", e)
		}
		return err
	}

	// 3. 用新图重发签到卡。
	return h.checkins.SendCard(c, s, u, r, &image, "已更换背景。"+paid)
}
