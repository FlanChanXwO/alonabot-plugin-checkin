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
)

// settle 模拟功能包传入的结算规则，每次签到产生 50 枚待发放金币。
func settle(at time.Time) func(User) (User, Record) {
	return func(u User) (User, Record) {
		u.Name, u.LastDate = u.ID, at.Format(time.DateOnly)
		u.Total++
		return u, Record{User: u.ID, Date: u.LastDate, Coins: 50, Pending: true, Total: u.Total}
	}
}

// checkIn 在 12 月 n 日的中午签到。
func checkIn(t *testing.T, s Store, user, session string, n int) (User, bool) {
	t.Helper()
	at := noon(n)
	u, _, created, err := s.CheckIn(t.Context(), Visit{User: user, Name: user, Session: session, At: at}, settle(at))
	if err != nil {
		t.Error(err)
	}
	return u, created
}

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

func noon(n int) time.Time { return time.Date(2026, 12, n, 12, 0, 0, 0, time.UTC) }

// 不同群同时签到只结算一次，结算结果和待发放金币都能读回。
func TestCheckInOncePerDay(t *testing.T) {
	s, ctx := open(t), t.Context()
	var group sync.WaitGroup
	var settled atomic.Int64
	for _, session := range []string{"a", "b", "c", "d", "e", "f"} {
		group.Go(func() {
			if _, created := checkIn(t, s, "qq:1", session, 1); created {
				settled.Add(1)
			}
		})
	}
	group.Wait()
	if settled.Load() != 1 {
		t.Fatalf("settled %d times", settled.Load())
	}
	user, created := checkIn(t, s, "qq:1", "a", 2)
	if saved, err := s.User(ctx, "qq:1"); err != nil || !created || saved != user || saved.Total != 2 {
		t.Fatalf("%+v %+v %v", saved, user, err)
	}

	pending, err := s.Pending(ctx, "")
	if err != nil || len(pending) != 2 || pending[0].Coins != 50 {
		t.Fatal(pending, err)
	}
	if err := s.Paid(ctx, pending[0]); err != nil {
		t.Fatal(err)
	}
	if pending, err = s.Pending(ctx, "qq:1"); err != nil || len(pending) != 1 || pending[0].Date != "2026-12-02" {
		t.Fatal(pending, err)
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
	delivered := 0
	extend := func(User) (string, string) { delivered++; return "2026-12-01", "2026-12-03" }
	for range 2 {
		if err := s.Complete(ctx, first, GrantBoost("qq:1", extend)); err != nil {
			t.Fatal(err)
		}
	}
	if u, err := s.User(ctx, "qq:1"); err != nil || delivered != 1 || u.BoostFrom != "2026-12-01" || u.BoostUntil != "2026-12-03" {
		t.Fatal(u, err)
	}
	if next, err := s.PlaceOrder(ctx, "qq:1", "boost/3", 900); err != nil || next.Key == first.Key || next.Price != 900 {
		t.Fatal(next, err)
	}
}

// 同一天可以进入多个会话的排行，天数和连签只计在本会话签到的日期。
func TestRankingsPerSession(t *testing.T) {
	s, ctx := open(t), t.Context()
	// one 每天先在 a 签到，two 只在 b 签到。
	for n := 1; n <= 5; n++ {
		checkIn(t, s, "one", "a", n)
		if n == 2 || n >= 4 {
			checkIn(t, s, "one", "b", n)
			checkIn(t, s, "one", "b", n)
		}
		if n == 3 || n == 5 {
			checkIn(t, s, "two", "b", n)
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
	check("today", ranks, err, Rank{"one", "one", noon(5).UnixMilli()}, Rank{"two", "two", noon(5).UnixMilli()})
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
