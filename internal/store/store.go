// Package store 保存签到记录、养成数据、主题和未完成的订单。
package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
)

// DateLayout 是日期列和命令参数共用的格式。
const DateLayout = "2006-01-02"

// Migrations 创建签到数据表，由插件登记。
var Migrations = []sqlitedb.Migration{{ID: 1, Up: func(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `
CREATE TABLE users (
	user TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	total INTEGER NOT NULL DEFAULT 0,
	streak INTEGER NOT NULL DEFAULT 0,
	best_streak INTEGER NOT NULL DEFAULT 0,
	last_date TEXT NOT NULL DEFAULT '',
	affection INTEGER NOT NULL DEFAULT 0,
	title TEXT NOT NULL DEFAULT '',
	birthday TEXT NOT NULL DEFAULT '',
	theme TEXT NOT NULL DEFAULT '',
	boost_from TEXT NOT NULL DEFAULT '',
	boost_until TEXT NOT NULL DEFAULT ''
);
CREATE TABLE checkins (
	user TEXT NOT NULL REFERENCES users (user),
	date TEXT NOT NULL,
	coins INTEGER NOT NULL,
	pending INTEGER NOT NULL,
	affection INTEGER NOT NULL,
	streak INTEGER NOT NULL,
	total INTEGER NOT NULL,
	boosted INTEGER NOT NULL,
	greeting TEXT NOT NULL DEFAULT '',
	background TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (user, date)
);
CREATE INDEX checkins_pending ON checkins (user) WHERE pending;
CREATE TABLE attendance (
	session TEXT NOT NULL,
	user TEXT NOT NULL REFERENCES users (user),
	date TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	PRIMARY KEY (session, user, date)
);
CREATE TABLE backgrounds (
	session TEXT NOT NULL,
	pid TEXT NOT NULL,
	date TEXT NOT NULL,
	PRIMARY KEY (session, pid)
);
CREATE TABLE themes (
	user TEXT NOT NULL,
	theme TEXT NOT NULL,
	PRIMARY KEY (user, theme)
);
CREATE TABLE orders (
	user TEXT NOT NULL,
	product TEXT NOT NULL,
	key TEXT NOT NULL,
	price INTEGER NOT NULL,
	PRIMARY KEY (user, product)
);`)
	return err
}}}

// Store 读写签到数据库。
type Store struct{ DB *sql.DB }

// Open 返回当前插件的数据库。
func Open(ctx context.Context) (Store, error) {
	db, err := sqlitedb.Open(ctx)
	return Store{DB: db}, err
}

// User 是一个平台用户的养成数据，没有记录时除 ID 外均为零值。
type User struct {
	ID, Name                  string
	Total, Streak, BestStreak int64
	LastDate                  string
	Affection                 int64
	Title, Birthday, Theme    string
	BoostFrom, BoostUntil     string
}

// CurrentStreak 返回截至 today 仍然有效的连签天数。
func (u User) CurrentStreak(today string) int64 {
	if u.LastDate == today || u.LastDate == AddDays(today, -1) {
		return u.Streak
	}
	return 0
}

// Boosted 报告加持在这一天是否有效。
func (u User) Boosted(day string) bool {
	return u.BoostFrom != "" && u.BoostFrom <= day && day <= u.BoostUntil
}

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

// AddDays 对日期加减天数。
func AddDays(day string, n int) string {
	t, _ := time.Parse(DateLayout, day) // 日期均由本插件写入。
	return t.AddDate(0, 0, n).Format(DateLayout)
}

const userColumns = "user, name, total, streak, best_streak, last_date, affection, title, birthday, theme, boost_from, boost_until"

func scanUser(scan func(...any) error) (u User, err error) {
	err = scan(&u.ID, &u.Name, &u.Total, &u.Streak, &u.BestStreak, &u.LastDate, &u.Affection, &u.Title, &u.Birthday, &u.Theme, &u.BoostFrom, &u.BoostUntil)
	return u, err
}

type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func findUser(ctx context.Context, q querier, id string) (User, error) {
	u, err := scanUser(q.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE user = ?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return User{ID: id}, nil
	}
	return u, err
}

// User 返回用户数据，不会为没有签到过的用户建档。
func (s Store) User(ctx context.Context, id string) (User, error) { return findUser(ctx, s.DB, id) }

// CheckIn 结算当天的签到。当天已签到时返回原记录和 created=false，
// 但仍计入 session 的排行，因此同一天可以进入多个会话的排行。
// linked 为 true 时金币记为待发放，由调用方向钱包入账后调用 Paid。
func (s Store) CheckIn(ctx context.Context, id, name, session string, now time.Time, linked bool, rules reward.Rules) (user User, record Record, created bool, err error) {
	today := now.Format(DateLayout)
	base := rules.Draw()
	err = s.transact(ctx, func(tx *sql.Tx) error {
		// 1. 主键冲突之前先读当天记录，重复签到不改动任何数据。
		if user, err = findUser(ctx, tx, id); err != nil {
			return err
		}
		if user.LastDate == today {
			if record, err = findRecord(ctx, tx, id, today); err != nil {
				return err
			}
			return attend(ctx, tx, session, id, now)
		}

		// 2. 按签到前的关系等级计算奖励。
		user.Streak = user.CurrentStreak(today) + 1
		user.BestStreak = max(user.BestStreak, user.Streak)
		user.Total++
		boosted := user.Boosted(today)
		gain := rules.Apply(base, user.Streak, user.Affection, boosted)
		if !linked {
			gain.Coins = 0
		}
		user.Affection += gain.Affection
		user.LastDate, user.Name = today, name
		record = Record{
			User: id, Date: today, Coins: gain.Coins, Pending: gain.Coins > 0, Affection: gain.Affection,
			Streak: user.Streak, Total: user.Total, Boosted: boosted,
		}

		// 3. 用户和记录在同一事务内写入。
		if _, err := tx.ExecContext(ctx, `INSERT INTO users (user, name, total, streak, best_streak, last_date, affection) VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (user) DO UPDATE SET name = excluded.name, total = excluded.total, streak = excluded.streak,
				best_streak = excluded.best_streak, last_date = excluded.last_date, affection = excluded.affection`,
			id, name, user.Total, user.Streak, user.BestStreak, today, user.Affection); err != nil {
			return err
		}
		created = true
		if _, err := tx.ExecContext(ctx, `INSERT INTO checkins (user, date, coins, pending, affection, streak, total, boosted) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			id, today, record.Coins, record.Pending, record.Affection, record.Streak, record.Total, boosted); err != nil {
			return err
		}
		return attend(ctx, tx, session, id, now)
	})
	return user, record, created && err == nil, err
}

// attend 记下用户当天在会话中签到过，重复签到保留最早的时间。
func attend(ctx context.Context, e execer, session, user string, now time.Time) error {
	_, err := e.ExecContext(ctx, "INSERT INTO attendance (session, user, date, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
		session, user, now.Format(DateLayout), now.UnixMilli())
	return err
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

// UsedBackgrounds 返回会话在 today 和前一天用过的背景作品 ID。
func (s Store) UsedBackgrounds(ctx context.Context, session, today string) ([]string, error) {
	return query(ctx, s.DB, func(scan func(...any) error) (pid string, err error) { return pid, scan(&pid) },
		"SELECT pid FROM backgrounds WHERE session = ? AND date >= ?", session, AddDays(today, -1))
}

// ClaimBackground 占用一张背景，会话在 today 或前一天已经用过时返回 false。
func (s Store) ClaimBackground(ctx context.Context, session, pid, today string) (bool, error) {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO backgrounds (session, pid, date) VALUES (?, ?, ?)
		ON CONFLICT (session, pid) DO UPDATE SET date = excluded.date WHERE date < ?`, session, pid, today, AddDays(today, -1))
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

// ReleaseBackground 取消占用，用于最终没有采用的背景。
func (s Store) ReleaseBackground(ctx context.Context, session, pid string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM backgrounds WHERE session = ? AND pid = ?", session, pid)
	return err
}

// SetTitle 佩戴称号。
func (s Store) SetTitle(ctx context.Context, user, title string) error {
	return s.set(ctx, "title", user, title)
}

// SetBirthday 保存 "01-02" 格式的生日，空值为清除。
func (s Store) SetBirthday(ctx context.Context, user, birthday string) error {
	return s.set(ctx, "birthday", user, birthday)
}

// SetTheme 切换主题。
func (s Store) SetTheme(ctx context.Context, user, theme string) error {
	return s.set(ctx, "theme", user, theme)
}

func (s Store) set(ctx context.Context, column, user, value string) error {
	_, err := s.DB.ExecContext(ctx, "INSERT INTO users (user, "+column+") VALUES (?, ?) ON CONFLICT (user) DO UPDATE SET "+column+" = excluded."+column, user, value)
	return err
}

// Themes 返回用户买过的主题 ID。
func (s Store) Themes(ctx context.Context, user string) ([]string, error) {
	return query(ctx, s.DB, func(scan func(...any) error) (id string, err error) { return id, scan(&id) },
		"SELECT theme FROM themes WHERE user = ?", user)
}

// Rank 是排行榜中的一行。
type Rank struct {
	User, Name string
	Value      int64
}

// Today 按签到先后返回会话当天的签到用户，Value 为毫秒时间戳。
func (s Store) Today(ctx context.Context, session, today string) ([]Rank, error) {
	return s.ranks(ctx, "SELECT user, name, created_at FROM attendance JOIN users USING (user) WHERE session = ? AND date = ? ORDER BY created_at, user", session, today)
}

// Totals 返回会话中的签到天数排行，month 为 "2006-01" 格式，空值统计全部日期。
func (s Store) Totals(ctx context.Context, session, month string) ([]Rank, error) {
	return s.ranks(ctx, `SELECT user, name, COUNT(*) AS days FROM attendance JOIN users USING (user)
		WHERE session = ? AND date LIKE ? || '%' GROUP BY user ORDER BY days DESC, MIN(created_at), user`, session, month)
}

// Streaks 返回会话中的连签排行，只计在这个会话签到的日期，已中断的不计。
func (s Store) Streaks(ctx context.Context, session, today string) ([]Rank, error) {
	// 按日期倒序编号后，连续日期与编号之和相同，据此分段。
	return s.ranks(ctx, `WITH runs AS (
			SELECT user, date, created_at, julianday(date) + ROW_NUMBER() OVER (PARTITION BY user ORDER BY date DESC) AS run
			FROM attendance WHERE session = ?
		)
		SELECT user, name, COUNT(*) AS days FROM runs JOIN users USING (user)
		GROUP BY user, run HAVING MAX(date) >= ? ORDER BY days DESC, MIN(created_at), user`, session, AddDays(today, -1))
}

func (s Store) ranks(ctx context.Context, text string, args ...any) ([]Rank, error) {
	return query(ctx, s.DB, func(scan func(...any) error) (r Rank, err error) { return r, scan(&r.User, &r.Name, &r.Value) }, text, args...)
}

// Order 是已提交但结果可能未知的购买。Key 和 Price 在完成前保持不变。
type Order struct {
	User, Product, Key string
	Price              int64
}

// PlaceOrder 返回商品的未完成订单，没有时以 price 新建。
func (s Store) PlaceOrder(ctx context.Context, user, product string, price int64) (Order, error) {
	o := Order{User: user, Product: product}
	err := s.transact(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO orders (user, product, key, price) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING", user, product, rand.Text(), price); err != nil {
			return err
		}
		return tx.QueryRowContext(ctx, "SELECT key, price FROM orders WHERE user = ? AND product = ?", user, product).Scan(&o.Key, &o.Price)
	})
	return o, err
}

// CancelOrder 删除没有扣款的订单。
func (s Store) CancelOrder(ctx context.Context, o Order) error {
	_, err := s.closeOrder(ctx, s.DB, o)
	return err
}

func (s Store) closeOrder(ctx context.Context, e execer, o Order) (bool, error) {
	result, err := e.ExecContext(ctx, "DELETE FROM orders WHERE user = ? AND product = ? AND key = ?", o.User, o.Product, o.Key)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

// Delivery 在订单完成的事务内发放商品。
type Delivery func(context.Context, *sql.Tx) error

// Complete 关闭订单并发货，同一订单只发一次。
func (s Store) Complete(ctx context.Context, o Order, deliver Delivery) error {
	return s.transact(ctx, func(tx *sql.Tx) error {
		open, err := s.closeOrder(ctx, tx, o)
		if err != nil || !open {
			return err
		}
		return deliver(ctx, tx)
	})
}

// GrantTheme 解锁并切换主题。
func GrantTheme(user, theme string) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "INSERT INTO themes (user, theme) VALUES (?, ?) ON CONFLICT DO NOTHING", user, theme); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO users (user, theme) VALUES (?, ?) ON CONFLICT (user) DO UPDATE SET theme = excluded.theme", user, theme)
		return err
	}
}

// GrantBoost 延长加持。当天已签到时从次日开始，仍在有效期内时顺延。
func GrantBoost(user, today string, days int) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error {
		u, err := findUser(ctx, tx, user)
		if err != nil {
			return err
		}
		from := today
		if u.LastDate == today {
			from = AddDays(today, 1)
		}
		if u.BoostUntil >= from {
			u.BoostUntil = AddDays(u.BoostUntil, days)
		} else {
			u.BoostFrom, u.BoostUntil = from, AddDays(from, days-1)
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO users (user, boost_from, boost_until) VALUES (?, ?, ?) ON CONFLICT (user) DO UPDATE SET boost_from = excluded.boost_from, boost_until = excluded.boost_until", user, u.BoostFrom, u.BoostUntil)
		return err
	}
}

// GrantBackground 替换当天的背景。
func GrantBackground(r Record) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error { return saveBackground(ctx, tx, r) }
}

type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func query[T any](ctx context.Context, db *sql.DB, scan func(func(...any) error) (T, error), text string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, text, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []T
	for rows.Next() {
		item, err := scan(rows.Scan)
		if err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s Store) transact(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
