// Package background 为签到卡和日历提供背景图。
//
// 每种来源实现 Source 并在 New 中登记。没有背景不影响签到，卡片会改用主题自带的画框。
package background

import (
	"context"
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Image 是一张背景，零值表示没有背景。
type Image struct {
	Content []byte
	Artwork *artwork.Reference // 作品信息，不是在线作品时为空。
}

// Credit 返回作品署名，没有作品信息时为空。
func (i Image) Credit() string {
	if i.Artwork == nil {
		return ""
	}
	return fmt.Sprintf("%s · %s · PID %s", i.Artwork.Title, i.Artwork.Author, i.Artwork.PID)
}

// Source 是背景的一种来源。
type Source interface {
	// ForCheckIn 返回 r 这次签到的背景。同一天重复调用应尽量返回同一张图。
	ForCheckIn(ctx context.Context, r store.Record) (Image, error)
	// ForMonth 返回月历的背景，records 是当月的签到，按日期排列。
	ForMonth(ctx context.Context, records []store.Record) (Image, error)
}

// Replacer 由可以更换当天背景的来源实现，/刷新背景 只对这些来源开放。
type Replacer interface {
	// Next 选一张与 r 当前背景不同的图，但不保存到签到记录。
	Next(ctx context.Context, r store.Record) (Image, error)
	// Release 放弃 Next 选出的图，让它可以再次被选中。
	Release(ctx context.Context, i Image) error
}

// New 按 background_mode 选择来源。session 是当前会话，用来避免同一个群重复出图。
// 选择了 pixiv 但没有安装画境拾珍时，返回没有背景的来源。
func New(ctx context.Context, cfg config.Config, s store.Store, session string) (Source, error) {
	switch mode := cfg.String("background_mode"); mode {
	case "pixiv":
		if ok, err := link.Available(ctx, artwork.Target); err != nil || !ok {
			return none{}, err
		}
		return online{store: s, session: session, tags: cfg.Strings("background_tags")}, nil
	case "custom":
		return custom{location: cfg.String("custom_background")}, nil
	case "none":
		return none{}, nil
	default:
		return nil, fmt.Errorf("unknown background_mode %q", mode)
	}
}

// none 始终没有背景。
type none struct{}

func (none) ForCheckIn(context.Context, store.Record) (Image, error) { return Image{}, nil }
func (none) ForMonth(context.Context, []store.Record) (Image, error) { return Image{}, nil }
