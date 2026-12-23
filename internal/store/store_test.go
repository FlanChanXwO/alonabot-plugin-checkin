package store

import (
	"database/sql"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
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

// 同一天可以进入多个会话的排行，天数和连签只计在本会话签到的日期。
func TestRankingsPerSession(t *testing.T) {
	s, ctx := open(t), t.Context()
	checkIn := func(user, session string, n int) {
		t.Helper()
		if _, _, _, err := s.CheckIn(ctx, user, user, session, day(n), false, rules); err != nil {
			t.Fatal(err)
		}
	}
	// one 每天先在 a 签到，two 只在 b 签到。
	for n := 1; n <= 5; n++ {
		checkIn("one", "a", n)
		if n == 2 || n >= 4 {
			checkIn("one", "b", n)
			checkIn("one", "b", n)
		}
		if n == 3 || n == 5 {
			checkIn("two", "b", n)
		}
	}

	check := func(name string, ranks []Rank, err error, want ...Rank) {
		t.Helper()
		if err != nil || !slices.Equal(ranks, want) {
			t.Errorf("%s: got %v %v, want %v", name, ranks, err, want)
		}
	}
	today := "2026-12-05"
	ranks, err := s.Today(ctx, "b", today)
	check("today", ranks, err, Rank{"one", "one", day(5).UnixMilli()}, Rank{"two", "two", day(5).UnixMilli()})
	ranks, err = s.Totals(ctx, "a", "")
	check("total a", ranks, err, Rank{"one", "one", 5})
	ranks, err = s.Totals(ctx, "b", "2026-12")
	check("month b", ranks, err, Rank{"one", "one", 3}, Rank{"two", "two", 2})
	ranks, err = s.Totals(ctx, "b", "2026-11")
	check("last month", ranks, err)
	ranks, err = s.Streaks(ctx, "b", today)
	check("streak b", ranks, err, Rank{"one", "one", 2}, Rank{"two", "two", 1})
	ranks, err = s.Streaks(ctx, "b", "2026-12-06")
	check("streak kept until the next day", ranks, err, Rank{"one", "one", 2}, Rank{"two", "two", 1})
	ranks, err = s.Streaks(ctx, "b", "2026-12-07")
	check("streak broken", ranks, err)
}

// 背景在会话内两天不重复，并发时只有一方能占用。
func TestClaimBackground(t *testing.T) {
	s, ctx := open(t), t.Context()
	var group sync.WaitGroup
	var claimed atomic.Int64
	for range 8 {
		group.Go(func() {
			ok, err := s.ClaimBackground(ctx, "a", "9", "2026-12-01")
			if err != nil {
				t.Error(err)
			}
			if ok {
				claimed.Add(1)
			}
		})
	}
	group.Wait()
	if claimed.Load() != 1 {
		t.Fatalf("claimed %d times", claimed.Load())
	}
	for _, tc := range []struct {
		session, today string
		want           bool
	}{{"a", "2026-12-02", false}, {"b", "2026-12-02", true}, {"a", "2026-12-03", true}, {"a", "2026-12-04", false}} {
		used, err := s.UsedBackgrounds(ctx, tc.session, tc.today)
		if err != nil || slices.Contains(used, "9") == tc.want {
			t.Errorf("%+v: used %v %v", tc, used, err)
		}
		if ok, err := s.ClaimBackground(ctx, tc.session, "9", tc.today); err != nil || ok != tc.want {
			t.Errorf("%+v: %v %v", tc, ok, err)
		}
	}
}
