// Package ranking 展示当前会话的签到排行。
package ranking

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// size 是展示的名次数，发送者排在后面时额外显示自己的一行。
const size = 10

// board 是一种排行。
type board struct {
	name string // 命令中使用的名称。
	// load 按名次返回会话中的全部用户。
	load func(ctx context.Context, s store.Store, session, today string) ([]store.Rank, error)
	// value 把 Rank.Value 转成展示文字。
	value func(int64) string
}

// boards 是全部排行，第一种是默认排行。新增排行时在 store 添加查询，再在这里加一项。
var boards = []board{
	{"今日", func(ctx context.Context, s store.Store, session, today string) ([]store.Rank, error) {
		return s.Today(ctx, session, today)
	}, clock},
	{"月榜", func(ctx context.Context, s store.Store, session, today string) ([]store.Rank, error) {
		return s.Totals(ctx, session, today[:len(day.MonthLayout)])
	}, days},
	{"连签", func(ctx context.Context, s store.Store, session, today string) ([]store.Rank, error) {
		return s.Streaks(ctx, session, today)
	}, days},
	{"累计", func(ctx context.Context, s store.Store, session, _ string) ([]store.Rank, error) {
		return s.Totals(ctx, session, "")
	}, days},
}

func days(v int64) string { return fmt.Sprintf("%d 天", v) }

func clock(v int64) string { return time.UnixMilli(v).In(day.Beijing).Format(time.TimeOnly) }

// Register 登记排行命令。
func Register(p *sdk.Plugin) {
	p.Command("签到排行").Description("查看本会话的签到排行").Handle(show)
}

type rankingArgs struct {
	Board *string `arg:"kind"`
}

func show(c *sdk.CommandContext, a rankingArgs) error {
	b, ok := boards[0], true
	if a.Board != nil {
		b, ok = findBoard(*a.Board)
	}
	if !ok {
		names := make([]string, len(boards))
		for i, b := range boards {
			names[i] = b.name
		}
		return c.Reply("可选排行：" + strings.Join(names, "、") + "。")
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	ranks, err := b.load(c, s, c.Session(), day.Today())
	if err != nil {
		return err
	}
	if len(ranks) == 0 {
		return c.Reply("这个会话还没有签到记录。")
	}
	lines := []string{"签到排行 · " + b.name}
	for i, r := range ranks {
		if i < size || r.User == c.User() {
			lines = append(lines, fmt.Sprintf("%d. %s · %s", i+1, r.Name, b.value(r.Value)))
		}
	}
	return c.Reply(strings.Join(lines, "\n"))
}

func findBoard(name string) (board, bool) {
	for _, b := range boards {
		if b.name == name {
			return b, true
		}
	}
	return board{}, false
}
