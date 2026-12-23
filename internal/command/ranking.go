package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

const rankingSize = 10

type rankingArgs struct {
	Kind string `arg:"kind" default:"今日"`
}

func (h *Handler) ranking(c *sdk.CommandContext, a rankingArgs) error {
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	day := today()
	value := func(v int64) string { return fmt.Sprintf("%d 天", v) }
	var ranks []store.Rank
	switch a.Kind {
	case "今日":
		value = func(v int64) string { return time.UnixMilli(v).In(beijing).Format(time.TimeOnly) }
		ranks, err = s.Today(c, c.Session(), day)
	case "月榜":
		ranks, err = s.Totals(c, c.Session(), day[:len(monthLayout)])
	case "连签":
		ranks, err = s.Streaks(c, c.Session(), day)
	case "累计":
		ranks, err = s.Totals(c, c.Session(), "")
	default:
		return c.Reply("可选排行：今日、月榜、连签、累计。")
	}
	if err != nil {
		return err
	}
	if len(ranks) == 0 {
		return c.Reply("这个会话还没有签到记录。")
	}
	lines := []string{"签到排行 · " + a.Kind}
	for i, r := range ranks {
		if i < rankingSize || r.User == c.User() {
			lines = append(lines, fmt.Sprintf("%d. %s · %s", i+1, r.Name, value(r.Value)))
		}
	}
	return c.Reply(strings.Join(lines, "\n"))
}
