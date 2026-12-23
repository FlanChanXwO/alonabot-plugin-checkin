package checkin

import (
	"testing"
	"time"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// 次日延续连签，断签后重新计算但保留最长连签，没有钱包时不产生待发放金币。
func TestSettle(t *testing.T) {
	rules := reward.Rules{CoinMin: 50, CoinMax: 100, StepDays: 7}
	user := store.User{ID: "qq:1", BoostFrom: "2026-12-02", BoostUntil: "2026-12-02"}
	for _, tc := range []struct {
		day                 int
		linked, boosted     bool
		streak, best, total int64
	}{{1, true, false, 1, 1, 1}, {2, false, true, 2, 2, 2}, {3, false, false, 3, 3, 3}, {5, true, false, 1, 3, 4}} {
		visit := store.Visit{User: user.ID, Name: "one", At: time.Date(2026, 12, tc.day, 12, 0, 0, 0, time.UTC)}
		before := user.Affection
		var record store.Record
		user, record = settle(rules, visit, tc.linked)(user)
		if user.Streak != tc.streak || user.BestStreak != tc.best || user.Total != tc.total || user.Affection != before+record.Affection {
			t.Errorf("day %d: %+v", tc.day, user)
		}
		if record.Boosted != tc.boosted || record.Pending != tc.linked || record.Pending != (record.Coins > 0) {
			t.Errorf("day %d: %+v", tc.day, record)
		}
	}
}
