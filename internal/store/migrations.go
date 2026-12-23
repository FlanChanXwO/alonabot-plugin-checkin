package store

import (
	"context"
	"database/sql"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// Migrations 创建签到数据表，由 plugin.go 登记。
// 正式发布后不要修改已有的迁移，表结构变化时在末尾追加新的 ID。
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
