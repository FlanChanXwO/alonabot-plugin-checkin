package checkin

import (
	"context"
	"log/slog"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/coin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// settle 返回本次签到的结算函数，交给 store 在事务内执行。
// 收益按签到前的关系等级和当天的加持计算，linked 为 false 时不发金币。
func settle(rules reward.Rules, v store.Visit, linked bool) func(store.User) (store.User, store.Record) {
	base := rules.Draw()
	return func(u store.User) (store.User, store.Record) {
		today := v.At.Format(day.Layout)
		boosted := u.Boosted(today)
		u.Streak = u.CurrentStreak(today) + 1
		u.BestStreak = max(u.BestStreak, u.Streak)
		u.Total++

		gain := rules.Apply(base, u.Streak, u.Affection, boosted)
		if !linked {
			gain.Coins = 0
		}
		u.Affection += gain.Affection
		u.LastDate, u.Name = today, v.Name
		return u, store.Record{
			User: u.ID, Date: today, Coins: gain.Coins, Pending: gain.Coins > 0, Affection: gain.Affection,
			Streak: u.Streak, Total: u.Total, Boosted: boosted,
		}
	}
}

// pay 发放未确认的签到金币，user 为空时处理所有用户。
// 每次签到的交易号固定，重复调用不会多发。钱包没有确认的记录会保留，等下次再试。
func pay(ctx context.Context, s store.Store, coins *coin.Client, user string) error {
	records, err := s.Pending(ctx, user)
	if err != nil {
		return err
	}
	for _, r := range records {
		if err := coins.Credit(ctx, r.User, r.CoinKey(), r.Date+" 签到", r.Coins); err != nil {
			slog.Warn("The wallet did not confirm check-in coins, they stay pending", "date", r.Date, "error", err)
			continue
		}
		if err := s.Paid(ctx, r); err != nil {
			return err
		}
	}
	return nil
}
