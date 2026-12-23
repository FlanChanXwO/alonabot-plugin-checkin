package store

import (
	"context"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

// UsedBackgrounds 返回会话在 today 和前一天用过的背景作品 ID。
func (s Store) UsedBackgrounds(ctx context.Context, session, today string) ([]string, error) {
	return query(ctx, s.DB, func(scan func(...any) error) (pid string, err error) { return pid, scan(&pid) },
		"SELECT pid FROM backgrounds WHERE session = ? AND date >= ?", session, day.Add(today, -1))
}

// ClaimBackground 占用一张背景，会话在 today 或前一天已经用过时返回 false。
func (s Store) ClaimBackground(ctx context.Context, session, pid, today string) (bool, error) {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO backgrounds (session, pid, date) VALUES (?, ?, ?)
		ON CONFLICT (session, pid) DO UPDATE SET date = excluded.date WHERE date < ?`, session, pid, today, day.Add(today, -1))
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
