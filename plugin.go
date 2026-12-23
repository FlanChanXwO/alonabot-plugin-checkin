// Package plugin 组装签到插件：创建共用依赖，登记数据表，再让各功能登记自己的命令。
package plugin

import (
	"context"
	"embed"
	"errors"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/calendar"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/checkin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/coin"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/fortune"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/profile"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/ranking"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/shop"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

//go:embed plugin.yaml plugin_config_schema.json
var files embed.FS

// New 创建独立的签到插件实例。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(files))
	sqlitedb.Migrations(p, store.Migrations)

	coins := &coin.Client{}
	checkins := checkin.New(coins)
	goods := shop.New(coins, checkins)
	p.OnStart(func(context.Context) error {
		cfg := p.Config()
		coins.Load(cfg)
		return errors.Join(checkins.Load(cfg), goods.Load(cfg))
	})

	checkins.Register(p)
	goods.Register(p)
	profile.New(coins).Register(p)
	calendar.Register(p)
	ranking.Register(p)
	fortune.Register(p)
	return p
}
