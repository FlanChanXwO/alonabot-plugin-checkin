package profile

import (
	"fmt"
	"strings"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
)

func achievements(c *sdk.CommandContext) error {
	_, u, err := loadUser(c)
	if err != nil {
		return err
	}
	lines := []string{"签到成就"}
	for _, a := range reward.Achievements {
		mark := "未解锁"
		if a.Unlocked(u.Total, u.BestStreak) {
			mark = "已解锁"
		}
		lines = append(lines, fmt.Sprintf("%s · %s（%s）", mark, a.Title, a.Requirements))
	}
	return c.Reply(strings.Join(append(lines, "发送 /签到称号 名称 佩戴已解锁的称号"), "\n"))
}

type titleArgs struct {
	Title *string `arg:"title"`
}

// title 查看、佩戴或取下称号，只能佩戴已解锁的成就。
func title(c *sdk.CommandContext, a titleArgs) error {
	s, u, err := loadUser(c)
	if err != nil {
		return err
	}
	if a.Title == nil {
		if u.Title == "" {
			return c.Reply("还没有佩戴称号。发送 /签到成就 查看已解锁的称号。")
		}
		return c.Reply("当前称号：" + u.Title + "。发送 /签到称号 清除 可以取下。")
	}
	if *a.Title == "清除" {
		if err := s.SetTitle(c, u.ID, ""); err != nil {
			return err
		}
		return c.Reply("已取下称号。")
	}
	for _, x := range reward.Achievements {
		if x.Title != *a.Title {
			continue
		}
		if !x.Unlocked(u.Total, u.BestStreak) {
			return c.Reply("还没有解锁这个称号，条件是" + x.Requirements + "。")
		}
		if err := s.SetTitle(c, u.ID, x.Title); err != nil {
			return err
		}
		return c.Reply("已佩戴称号：" + x.Title)
	}
	return c.Reply("没有这个称号。发送 /签到成就 查看全部称号。")
}
