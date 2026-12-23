// Package store 保存签到记录、用户数据、排行、背景占用和未完成的订单。
//
// 键名、SQL 和事务只出现在这里。奖励怎么算、能不能购买等规则由功能包决定，
// 需要在事务内计算时以函数参数传入。
package store

import (
	"context"
	"database/sql"

	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"
)

// Store 读写签到数据库，可以并发使用。
type Store struct{ DB *sql.DB }

// Open 返回当前插件的数据库，连接由 SDK 管理，不需要关闭。
func Open(ctx context.Context) (Store, error) {
	db, err := sqlitedb.Open(ctx)
	return Store{DB: db}, err
}

// execer 由 *sql.DB 和 *sql.Tx 实现，让同一条语句可以在事务内外使用。
type execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// query 执行查询并逐行转换结果，任何一行失败都不返回部分结果。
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

// transact 在事务内执行 fn，fn 返回错误时回滚。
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
