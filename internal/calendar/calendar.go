// Package calendar 展示用户某个月的签到日历。
package calendar

import (
	"log/slog"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/background"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Register 登记日历命令。
func Register(p *sdk.Plugin) {
	p.Command("签到日历").Description("查看某个月的签到日历").Handle(show)
}

type monthArgs struct {
	Month *string `arg:"month"`
}

func show(c *sdk.CommandContext, a monthArgs) error {
	today := day.Today()
	month := today[:len(day.MonthLayout)]
	if a.Month != nil {
		t, err := time.Parse(day.MonthLayout, *a.Month)
		if err != nil || t.Format(day.MonthLayout) > month {
			return c.Reply("请使用年-月格式，且不能晚于本月，例如 " + month + "。")
		}
		month = t.Format(day.MonthLayout)
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	records, err := s.Month(c, c.User(), month)
	if err != nil {
		return err
	}
	return c.Continue(func(next *sdk.ContinuationContext) error {
		view, err := monthView(month, today, records)
		if err != nil {
			return err
		}
		image := backdrop(next, s, records)
		view.Background, view.Credit = image.Content, image.Credit()
		content, err := view.Render(next)
		return chat.SendImage(next, "", content, err, view.Text())
	})
}

// backdrop 按会话配置取得日历背景，取不到时返回空背景。
func backdrop(c chat.Context, s store.Store, records []store.Record) (image background.Image) {
	source, err := background.New(c, c.Config(), s, c.Session())
	if err == nil {
		image, err = source.ForMonth(c, records)
	}
	if err != nil {
		slog.Warn("Could not get a background, the calendar is sent without one", "error", err)
	}
	return image
}
