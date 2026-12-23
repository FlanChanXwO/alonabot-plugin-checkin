package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

const monthLayout = "2006-01"

type monthArgs struct {
	Month *string `arg:"month"`
}

func (h *Handler) calendar(c *sdk.CommandContext, a monthArgs) error {
	day := today()
	month := day[:len(monthLayout)]
	if a.Month != nil {
		t, err := time.Parse(monthLayout, *a.Month)
		if err != nil || t.Format(monthLayout) > month {
			return c.Reply("请使用年-月格式，且不能晚于本月，例如 " + month + "。")
		}
		month = t.Format(monthLayout)
	}
	links, err := h.links(c)
	if err != nil {
		return err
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
		view, err := monthView(month, day, records)
		if err != nil {
			return err
		}
		view.Background, view.Credit = monthBackground(next, records, links)
		image, err := view.Render(next)
		return sendImage(next, "", image, err, monthText(view))
	})
}

// monthView 按周一起始排列一个月的日期。
func monthView(month, today string, records []store.Record) (card.Calendar, error) {
	first, err := time.Parse(monthLayout, month)
	if err != nil {
		return card.Calendar{}, err
	}
	signed := make(map[string]store.Record, len(records))
	var coins int64
	for _, r := range records {
		signed[r.Date] = r
		coins += r.Coins
	}
	view := card.Calendar{Month: first.Format("2006 年 1 月"), AsOf: today, Checked: len(records)}
	if coins > 0 {
		view.Coins = fmt.Sprintf("+%d", coins)
	}
	week := make([]card.Day, (int(first.Weekday())+6)%7)
	for day := first; day.Month() == first.Month(); day = day.AddDate(0, 0, 1) {
		date := day.Format(store.DateLayout)
		cell := card.Day{Number: day.Day(), State: "missed", Today: date == today}
		if r, ok := signed[date]; ok {
			cell.State = "checked"
			if r.Coins > 0 {
				cell.Coins = fmt.Sprintf("+%d", r.Coins)
			}
		} else if date >= today {
			cell.State = "future"
		}
		if week = append(week, cell); len(week) == 7 {
			view.Weeks, week = append(view.Weeks, week), nil
		}
	}
	if len(week) > 0 {
		view.Weeks = append(view.Weeks, append(week, make([]card.Day, 7-len(week))...))
	}
	return view, nil
}

// monthBackground 使用当月最近一次签到的背景，按当前会话的规则重新核对。
func monthBackground(c chat, records []store.Record, links link.Links) ([]byte, string) {
	switch c.Config().String("background_mode") {
	case "custom":
		return customBackground(c, c.Config().String("custom_background")), ""
	case "pixiv":
		for i := len(records) - 1; i >= 0 && links.Pixiv; i-- {
			if records[i].Background == nil {
				continue
			}
			ref, data, err := link.Artwork(c, artwork.Request{Previous: records[i].Background})
			if err != nil {
				return nil, ""
			}
			return data, credit(&ref)
		}
	}
	return nil, ""
}

func monthText(v card.Calendar) string {
	if v.Checked == 0 {
		return v.Month + "还没有签到记录。"
	}
	var days []string
	for _, week := range v.Weeks {
		for _, d := range week {
			if d.State == "checked" {
				days = append(days, fmt.Sprint(d.Number))
			}
		}
	}
	text := fmt.Sprintf("%s已签到 %d 天", v.Month, v.Checked)
	if v.Coins != "" {
		text += "，金币 " + v.Coins
	}
	return text + "\n" + strings.Join(days, "、") + " 日"
}
