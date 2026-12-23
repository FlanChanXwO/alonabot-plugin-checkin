// Package coin 封装签到插件对钱包的全部调用。余额由钱包保存，这里不留副本。
package coin

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
)

// Client 调用钱包。启动时先用 Load 读取配置，之后可以并发使用。
type Client struct {
	enabled bool
}

// Load 读取管理员是否允许使用钱包。
func (c *Client) Load(cfg config.Config) { c.enabled = cfg.Bool("wallet_enabled") }

// Linked 报告金币功能是否可用。管理员关闭联动或没有安装钱包时为 false。
func (c *Client) Linked(ctx context.Context) (bool, error) {
	if !c.enabled {
		return false, nil
	}
	return link.Available(ctx, wallet.BalanceTarget)
}

// Credit 发放金币。返回错误时结果未知，应使用相同的 key 重试，钱包不会重复入账。
func (c *Client) Credit(ctx context.Context, user, key, reason string, amount int64) error {
	_, err := wallet.Credit.Call(ctx, wallet.Transaction{User: user, Key: key, Amount: amount, Reason: reason})
	return err
}

// Debit 扣除金币，余额不足时 Receipt.Applied 为 false。
// 返回错误时结果未知，应使用相同的 key 重试，钱包不会重复扣款。
func (c *Client) Debit(ctx context.Context, user, key, reason string, amount int64) (wallet.Receipt, error) {
	return wallet.Debit.Call(ctx, wallet.Transaction{User: user, Key: key, Amount: amount, Reason: reason})
}

// BalanceText 返回用于展示的余额，没有联动或读取失败时返回“暂不可用”。
func (c *Client) BalanceText(ctx context.Context, user string) string {
	if linked, err := c.Linked(ctx); err != nil || !linked {
		return "暂不可用"
	}
	r, err := wallet.Balance.Call(ctx, wallet.BalanceRequest{User: user})
	if err != nil {
		slog.Warn("Could not read the wallet balance", "error", err)
		return "暂不可用"
	}
	return fmt.Sprint(r.Balance)
}
