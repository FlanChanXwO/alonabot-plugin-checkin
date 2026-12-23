package profile

import (
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

type birthdayArgs struct {
	Date *string `arg:"date"`
}

func birthday(c *sdk.CommandContext, a birthdayArgs) error {
	s, u, err := loadUser(c)
	if err != nil {
		return err
	}
	if a.Date == nil {
		if u.Birthday == "" {
			return c.Reply("还没有设置生日。发送 /签到生日 06-15 设置。")
		}
		return c.Reply("生日：" + u.Birthday + "。发送 /签到生日 清除 可以删除。")
	}
	if *a.Date == "清除" {
		if err := s.SetBirthday(c, u.ID, ""); err != nil {
			return err
		}
		return c.Reply("已清除生日。")
	}
	// 补上闰年，让 02-29 也能通过校验。
	date, err := time.Parse(day.Layout, "2000-"+*a.Date)
	if err != nil {
		return c.Reply("请使用月-日格式，例如 06-15。")
	}
	value := date.Format("01-02")
	if err := s.SetBirthday(c, u.ID, value); err != nil {
		return err
	}
	return c.Reply("已设置生日：" + value)
}
