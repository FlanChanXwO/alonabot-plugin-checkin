package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/fortune"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

func loadUser(c *sdk.CommandContext) (store.Store, store.User, error) {
	s, err := store.Open(c)
	if err != nil {
		return s, store.User{}, err
	}
	u, err := s.User(c, c.User())
	return s, u, err
}

func (h *Handler) status(c *sdk.CommandContext) error {
	_, u, err := loadUser(c)
	if err != nil {
		return err
	}
	links, err := h.links(c)
	if err != nil {
		return err
	}
	day := today()
	signed := "未签到"
	if u.LastDate == day {
		signed = "已签到"
	}
	theme, ok := card.FindTheme(u.Theme)
	if !ok {
		theme = card.Themes[0]
	}
	lines := []string{
		"今日：" + signed,
		fmt.Sprintf("连续 %d 天，最长 %d 天，累计 %d 天", u.CurrentStreak(day), u.BestStreak, u.Total),
		fmt.Sprintf("好感度：%s · %s，%s", points(u.Affection), reward.LevelOf(u.Affection).Name, nextLevel(u.Affection)),
		"加持：" + boostStatus(u, day),
		"主题：" + theme.Name,
	}
	if u.Title != "" {
		lines = append(lines, "称号："+u.Title)
	}
	if u.Birthday != "" {
		lines = append(lines, "生日："+u.Birthday)
	}
	if links.Wallet {
		lines = append(lines, "金币余额："+balance(c, links, u.ID))
	}
	return c.Reply(strings.Join(lines, "\n"))
}

func boostStatus(u store.User, day string) string {
	switch {
	case u.BoostUntil < day:
		return "无"
	case u.BoostFrom > day:
		return fmt.Sprintf("%s 起生效，至 %s", u.BoostFrom, u.BoostUntil)
	}
	return "生效中，至 " + u.BoostUntil
}

func (h *Handler) achievements(c *sdk.CommandContext) error {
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

func (h *Handler) title(c *sdk.CommandContext, a titleArgs) error {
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

type birthdayArgs struct {
	Date *string `arg:"date"`
}

func (h *Handler) birthday(c *sdk.CommandContext, a birthdayArgs) error {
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
	day, err := time.Parse(store.DateLayout, "2000-"+*a.Date)
	if err != nil {
		return c.Reply("请使用月-日格式，例如 06-15。")
	}
	birthday := day.Format("01-02")
	if err := s.SetBirthday(c, u.ID, birthday); err != nil {
		return err
	}
	return c.Reply("已设置生日：" + birthday)
}

func (h *Handler) fortune(c *sdk.CommandContext) error {
	f := fortune.Of(c.User(), today())
	return c.Reply(fmt.Sprintf("今日运势：%s\n宜：%s\n忌：%s\n%s", f.Level, f.Good, f.Bad, f.Comment))
}
