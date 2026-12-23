package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

// Record 是一次签到的结算结果。
type Record struct {
	User, Date               string
	Coins                    int64
	Pending                  bool // 金币尚未得到钱包确认。
	Affection, Streak, Total int64
	Boosted                  bool
	Greeting                 string
	Background               *artwork.Reference
}

// CoinKey 是当次签到金币在钱包中的交易号。
func (r Record) CoinKey() string { return "checkin/" + r.Date + "/" + r.User }

// Visit 是一次签到请求。
type Visit struct {
	User, Name, Session string
	At                  time.Time
}

// CheckIn 在一个事务内完成当天的签到，settle 根据签到前的用户数据计算新的用户数据和记录。
//
// 当天已签到时不调用 settle，返回原记录和 created=false，但仍计入 Session 的排行，
// 因此同一天可以进入多个会话的排行。
func (s Store) CheckIn(ctx context.Context, v Visit, settle func(User) (User, Record)) (user User, record Record, created bool, err error) {
	today := v.At.Format(day.Layout)
	err = s.transact(ctx, func(tx *sql.Tx) error {
		// 1. 先查当天是否已签到，重复签到只补记会话。
		if user, err = findUser(ctx, tx, v.User); err != nil {
			return err
		}
		if user.LastDate == today {
			if record, err = findRecord(ctx, tx, v.User, today); err != nil {
				return err
			}
			return attend(ctx, tx, v)
		}

		// 2. 用户、记录和会话在同一事务内写入，避免只发奖励没有记录。
		user, record = settle(user)
		if _, err := tx.ExecContext(ctx, `INSERT INTO users (user, name, total, streak, best_streak, last_date, affection) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (user) DO UPDATE SET name = excluded.name, total = excluded.total, streak = excluded.streak,
				best_streak = excluded.best_streak, last_date = excluded.last_date, affection = excluded.affection`,
			user.ID, user.Name, user.Total, user.Streak, user.BestStreak, user.LastDate, user.Affection); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO checkins (user, date, coins, pending, affection, streak, total, boosted) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			record.User, record.Date, record.Coins, record.Pending, record.Affection, record.Streak, record.Total, record.Boosted); err != nil {
			return err
		}
		created = true
		return attend(ctx, tx, v)
	})
	return user, record, created && err == nil, err
}

const recordColumns = "user, date, coins, pending, affection, streak, total, boosted, greeting, background"

func scanRecord(scan func(...any) error) (r Record, err error) {
	var background string
	if err = scan(&r.User, &r.Date, &r.Coins, &r.Pending, &r.Affection, &r.Streak, &r.Total, &r.Boosted, &r.Greeting, &background); err != nil || background == "" {
		return r, err
	}
	return r, json.Unmarshal([]byte(background), &r.Background)
}

func findRecord(ctx context.Context, q querier, user, date string) (Record, error) {
	return scanRecord(q.QueryRowContext(ctx, "SELECT "+recordColumns+" FROM checkins WHERE user = ? AND date = ?", user, date).Scan)
}

func (s Store) records(ctx context.Context, where string, args ...any) ([]Record, error) {
	return query(ctx, s.DB, scanRecord, "SELECT "+recordColumns+" FROM checkins WHERE "+where, args...)
}

// Record 返回用户某天的签到，没有签到时 ok 为 false。
func (s Store) Record(ctx context.Context, user, date string) (record Record, ok bool, err error) {
	record, err = findRecord(ctx, s.DB, user, date)
	if errors.Is(err, sql.ErrNoRows) {
		return Record{}, false, nil
	}
	return record, err == nil, err
}

// Month 返回用户在 "2006-01" 这个月的签到记录，按日期排列。
func (s Store) Month(ctx context.Context, user, month string) ([]Record, error) {
	return s.records(ctx, "user = ? AND date LIKE ? || '-%' ORDER BY date", user, month)
}

// Pending 返回待补发金币的记录，user 为空时返回所有用户的。
func (s Store) Pending(ctx context.Context, user string) ([]Record, error) {
	return s.records(ctx, "pending AND (? = '' OR user = ?) ORDER BY date", user, user)
}

// Paid 标记当次金币已经入账。
func (s Store) Paid(ctx context.Context, r Record) error {
	_, err := s.DB.ExecContext(ctx, "UPDATE checkins SET pending = 0 WHERE user = ? AND date = ?", r.User, r.Date)
	return err
}

// SaveGreeting 记下当天展示的问候，重发卡片时保持不变。
func (s Store) SaveGreeting(ctx context.Context, r Record, greeting string) error {
	_, err := s.DB.ExecContext(ctx, "UPDATE checkins SET greeting = ? WHERE user = ? AND date = ?", greeting, r.User, r.Date)
	return err
}

// SaveBackground 记下当天使用的作品。
func (s Store) SaveBackground(ctx context.Context, r Record) error {
	return saveBackground(ctx, s.DB, r)
}

func saveBackground(ctx context.Context, e execer, r Record) error {
	data, err := json.Marshal(r.Background)
	if err != nil {
		return err
	}
	_, err = e.ExecContext(ctx, "UPDATE checkins SET background = ? WHERE user = ? AND date = ?", string(data), r.User, r.Date)
	return err
}
