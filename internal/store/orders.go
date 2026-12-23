package store

import (
	"context"
	"crypto/rand"
	"database/sql"
)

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

// GrantBoost 更新加持的起止日期，extend 根据购买时的用户数据计算新的日期。
func GrantBoost(user string, extend func(User) (from, until string)) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error {
		u, err := findUser(ctx, tx, user)
		if err != nil {
			return err
		}
		from, until := extend(u)
		_, err = tx.ExecContext(ctx, "INSERT INTO users (user, boost_from, boost_until) VALUES (?, ?, ?) ON CONFLICT (user) DO UPDATE SET boost_from = excluded.boost_from, boost_until = excluded.boost_until", user, from, until)
		return err
	}
}

// GrantBackground 替换当天的背景。
func GrantBackground(r Record) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error { return saveBackground(ctx, tx, r) }
}
