package store

import (
	"context"
	"database/sql"
	"errors"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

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
	if u.LastDate == today || u.LastDate == day.Add(today, -1) {
		return u.Streak
	}
	return 0
}

// Boosted 报告加持在这一天是否有效。
func (u User) Boosted(day string) bool {
	return u.BoostFrom != "" && u.BoostFrom <= day && day <= u.BoostUntil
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
