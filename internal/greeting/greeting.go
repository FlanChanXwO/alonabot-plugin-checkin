// Package greeting 提供签到卡上的问候语。
//
// 日常问候可以来自不同来源，每个来源实现 source 并在 newSource 中登记。
// 生日和纪念日固定使用内置文案。
package greeting

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk/config"
)

// Moment 是写问候时可以参考的签到情况。新来源需要更多信息时在这里增加字段。
type Moment struct {
	Rank int // 关系等级，见 reward.Level。
}

// source 是日常问候的一种来源。
type source interface {
	// Greet 返回一句可以直接放进卡片的问候。返回错误时由 Write 改用内置文案。
	Greet(context.Context, Moment) (string, error)
}

// newSource 按 greeting_mode 选择来源，配置项见 plugin_config_schema.json。
func newSource(cfg config.Config) (source, error) {
	switch mode := cfg.String("greeting_mode"); mode {
	case "hitokoto":
		return hitokoto{categories: cfg.Strings("hitokoto_categories")}, nil
	case "local":
		return builtin{}, nil
	default:
		return nil, fmt.Errorf("unknown greeting_mode %q", mode)
	}
}

// Write 用配置的来源写一句日常问候。来源不可用时改用内置文案，因此总能得到结果。
func Write(ctx context.Context, cfg config.Config, m Moment) string {
	s, err := newSource(cfg)
	if err == nil {
		var text string
		if text, err = s.Greet(ctx, m); err == nil {
			return text
		}
	}
	slog.Warn("Could not get a greeting, using a built-in one", "error", err)
	return builtin{}.text(m)
}
