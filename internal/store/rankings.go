package store

import (
	"context"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

// attend 记下用户当天在会话中签到过，重复签到保留最早的时间。
func attend(ctx context.Context, e execer, v Visit) error {
	_, err := e.ExecContext(ctx, "INSERT INTO attendance (session, user, date, created_at) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
		v.Session, v.User, v.At.Format(day.Layout), v.At.UnixMilli())
	return err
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
		GROUP BY user, run HAVING MAX(date) >= ? ORDER BY days DESC, MIN(created_at), user`, session, day.Add(today, -1))
}

func (s Store) ranks(ctx context.Context, text string, args ...any) ([]Rank, error) {
	return query(ctx, s.DB, func(scan func(...any) error) (r Rank, err error) { return r, scan(&r.User, &r.Name, &r.Value) }, text, args...)
}
