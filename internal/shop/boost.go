package shop

import (
	"fmt"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// boostOptions 是可以购买的加持天数和价格。
var boostOptions = []struct{ days, price int64 }{{1, 200}, {3, 500}, {7, 1000}}

// boost 是好感度加持，有效期内签到获得的好感度翻倍。
type boost struct{}

func (boost) name() string { return "加持" }

func (boost) listing() []string {
	lines := []string{fmt.Sprintf("加持期间签到获得的好感度翻 %d 倍：", reward.BoostFactor)}
	for _, option := range boostOptions {
		lines = append(lines, fmt.Sprintf("/签到商店 加持 %d · 价格 %d", option.days, option.price))
	}
	return lines
}

func (boost) quote(user, today string, days int64) (purchase, error) {
	for _, option := range boostOptions {
		if option.days == days {
			return purchase{
				user: user, product: fmt.Sprintf("boost/%d", days), reason: fmt.Sprintf("购买 %d 天加持", days), price: option.price,
				deliver: store.GrantBoost(user, func(u store.User) (string, string) { return extendBoost(u, today, int(days)) }),
			}, nil
		}
	}
	return purchase{}, chat.Notice("加持可选 1、3、7 天，例如 /签到商店 加持 3。")
}

func (boost) result(u store.User, today string) string {
	return "加持：" + reward.BoostText(u.BoostFrom, u.BoostUntil, today)
}

// extendBoost 返回购买 days 天后加持的起止日期。当天已签到时从次日开始，仍在有效期内时顺延。
func extendBoost(u store.User, today string, days int) (from, until string) {
	start := today
	if u.LastDate == today {
		start = day.Add(today, 1)
	}
	if u.BoostUntil >= start {
		return u.BoostFrom, day.Add(u.BoostUntil, days)
	}
	return start, day.Add(start, days-1)
}
