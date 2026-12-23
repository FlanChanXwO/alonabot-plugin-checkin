package shop

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// purchase 是一次确定了价格和发货方式的购买。
type purchase struct {
	user    string
	product string // 订单中的商品标识。同一用户、同一标识未完成的订单会继续使用，发布后不要改名。
	reason  string // 显示在钱包账单中。
	price   int64
	deliver store.Delivery
}

// buy 扣款并发货，返回可以接在回复后面的消费说明，免费时为空。
//
// 同一商品没有完成的订单会继续使用原来的交易号和价格。余额不足或钱包没有确认时返回 chat.Notice。
func (h *Handler) buy(ctx context.Context, s store.Store, p purchase) (string, error) {
	// 1. 扣款前保存订单，回执丢失后仍能找到这笔交易。
	order, err := s.PlaceOrder(ctx, p.user, p.product, p.price)
	if err != nil {
		return "", err
	}

	// 2. 只有钱包明确拒绝才取消订单，结果未知时保留。
	paid := ""
	if order.Price > 0 {
		r, err := h.coins.Debit(ctx, p.user, order.Key, p.reason, order.Price)
		if err != nil {
			slog.Warn("The wallet did not confirm a purchase, the order stays open", "product", p.product, "error", err)
			return "", chat.Notice("钱包没有确认这笔付款，暂未发货。稍后重新购买会继续这一笔，不会重复扣款。")
		}
		if !r.Applied {
			if err := s.CancelOrder(ctx, order); err != nil {
				return "", err
			}
			return "", chat.Notice(fmt.Sprintf("余额不足：需要 %d %s，现有 %d。", order.Price, r.Currency, r.Balance))
		}
		paid = fmt.Sprintf("已消费 %d %s，余额 %d。", order.Price, r.Currency, r.Balance)
	}

	// 3. 关闭订单和发货在同一事务内完成。
	return paid, s.Complete(ctx, order, p.deliver)
}
