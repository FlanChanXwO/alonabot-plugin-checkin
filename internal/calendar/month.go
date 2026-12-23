package calendar

import (
	"fmt"
	"time"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// monthView 把当月的签到记录排成日历，每周从周一开始。month 是 day.MonthLayout 格式。
func monthView(month, today string, records []store.Record) (card.Calendar, error) {
	first, err := time.Parse(day.MonthLayout, month)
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
	for d := first; d.Month() == first.Month(); d = d.AddDate(0, 0, 1) {
		date := d.Format(day.Layout)
		cell := card.Day{Number: d.Day(), State: card.Missed, Today: date == today}
		if r, ok := signed[date]; ok {
			cell.State = card.Checked
			if r.Coins > 0 {
				cell.Coins = fmt.Sprintf("+%d", r.Coins)
			}
		} else if date >= today {
			cell.State = card.Future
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
