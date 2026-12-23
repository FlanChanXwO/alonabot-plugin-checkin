// Package plugin 提供每日签到插件。
package plugin

import (
	"context"
	"embed"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/component"
	"github.com/AlonaBot/AlonaBot/sdk/sqlitedb"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/command"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

//go:embed plugin.yaml plugin_config_schema.json i18n
var files embed.FS

// New 创建独立的签到插件实例。
func New() *sdk.Plugin {
	p := sdk.NewPlugin(component.FromFS(files))
	sqlitedb.Migrations(p, store.Migrations)
	h := &command.Handler{}
	p.OnStart(func(context.Context) error { return h.Load(p.Config()) })
	h.Register(p)
	return p
}
