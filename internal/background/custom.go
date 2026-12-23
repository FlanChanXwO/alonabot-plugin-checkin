package background

import (
	"context"
	"os"
	"strings"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/webimage"
)

// custom 固定使用管理员指定的图片。
type custom struct {
	location string // Core 所在机器上的绝对路径或 HTTPS 地址，为空时没有背景。
}

func (s custom) ForCheckIn(ctx context.Context, _ store.Record) (Image, error) { return s.load(ctx) }

func (s custom) ForMonth(ctx context.Context, _ []store.Record) (Image, error) { return s.load(ctx) }

func (s custom) load(ctx context.Context) (i Image, err error) {
	switch {
	case s.location == "":
	case strings.HasPrefix(s.location, "https://"):
		i.Content, err = webimage.Download(ctx, s.location)
	default:
		i.Content, err = os.ReadFile(s.location)
	}
	return i, err
}
