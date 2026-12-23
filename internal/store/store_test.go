package store

import (
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
)

var rules = reward.Rules{CoinMin: 50, CoinMax: 100, StepDays: 7}

func open(t *testing.T) Store {
	t.Helper()
	db, err := sqlitedb.OpenFile(t.Context(), filepath.Join(t.TempDir(), "checkin.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	s := Store{DB: db}
	if err := s.transact(t.Context(), func(tx *sql.Tx) error { return Migrations[0].Up(t.Context(), tx) }); err != nil {
		t.Fatal(err)
	}
	return s
}

func day(n int) time.Time { return time.Date(2026, 12, n, 12, 0, 0, 0, time.UTC) }

// 不同群同时签到只结算一次，跨天延续连签，断签后重新计算。
func TestCheckInOncePerDay(t *testing.T) {
	s := open(t)
	var group sync.WaitGroup
	var mu sync.Mutex
	settled := 0
	for _, session := range []string{"a", "b", "c", "d", "e", "f"} {
		group.Go(func() {
			_, _, created, err := s.CheckIn(t.Context(), "qq:1", "one", session, day(1), true, rules)
			if err != nil {
				t.Error(err)
			}
			if created {
				mu.Lock()
				settled++
				mu.Unlock()
			}
		})
	}
	group.Wait()
	if settled != 1 {
		t.Fatalf("settled %d times", settled)
	}
	var user User
	for _, tc := range []struct {
		day                 int
		streak, best, total int64
	}{{2, 2, 2, 2}, {3, 3, 3, 3}, {5, 1, 3, 4}} {
		var err error
		if user, _, _, err = s.CheckIn(t.Context(), "qq:1", "one", "a", day(tc.day), false, rules); err != nil {
			t.Fatal(err)
		}
		if user.Streak != tc.streak || user.BestStreak != tc.best || user.Total != tc.total {
			t.Errorf("day %d: %+v", tc.day, user)
		}
	}
	// 只有联动钱包的那一天产生待发放金币，确认后不再出现。
	pending, err := s.Pending(t.Context(), "")
	if err != nil || len(pending) != 1 || pending[0].Coins < 50 {
		t.Fatal(pending, err)
	}
	if err := s.Paid(t.Context(), pending[0]); err != nil {
		t.Fatal(err)
	}
	if pending, err = s.Pending(t.Context(), "qq:1"); err != nil || len(pending) != 0 {
		t.Fatal(pending, err)
	}
	saved, err := s.User(t.Context(), "qq:1")
	if err != nil || saved != user {
		t.Fatalf("%+v %+v %v", saved, user, err)
	}
}

// 未完成的订单保留交易号和价格，同一订单只发一次货。
func TestOrderDeliversOnce(t *testing.T) {
	s, ctx := open(t), t.Context()
	first, err := s.PlaceOrder(ctx, "qq:1", "boost/3", 500)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s.PlaceOrder(ctx, "qq:1", "boost/3", 900)
	if err != nil || again != first {
		t.Fatal(first, again, err)
	}
	for range 2 {
		if err := s.Complete(ctx, first, GrantBoost("qq:1", "2026-12-01", 3)); err != nil {
			t.Fatal(err)
		}
	}
	if u, err := s.User(ctx, "qq:1"); err != nil || u.BoostFrom != "2026-12-01" || u.BoostUntil != "2026-12-03" {
		t.Fatal(u, err)
	}
	if next, err := s.PlaceOrder(ctx, "qq:1", "boost/3", 900); err != nil || next.Key == first.Key || next.Price != 900 {
		t.Fatal(next, err)
	}
}

// 当天签到后购买从次日生效，有效期内顺延，过期后重新开始。
func TestBoostDates(t *testing.T) {
	s, ctx := open(t), t.Context()
	if _, _, _, err := s.CheckIn(ctx, "qq:1", "one", "a", day(1), false, rules); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		today       string
		days        int
		from, until string
	}{
		{"2026-12-01", 1, "2026-12-02", "2026-12-02"},
		{"2026-12-01", 3, "2026-12-02", "2026-12-05"},
		{"2026-12-10", 7, "2026-12-10", "2026-12-16"},
	} {
		err := s.transact(ctx, func(tx *sql.Tx) error { return GrantBoost("qq:1", tc.today, tc.days)(ctx, tx) })
		if err != nil {
			t.Fatal(err)
		}
		if u, err := s.User(ctx, "qq:1"); err != nil || u.BoostFrom != tc.from || u.BoostUntil != tc.until {
			t.Fatalf("%+v: %+v %v", tc, u, err)
		}
	}
}
