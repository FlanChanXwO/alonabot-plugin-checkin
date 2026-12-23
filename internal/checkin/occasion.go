package checkin

import (
	"fmt"
	"strings"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/greeting"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// occasion 是签到当天值得纪念的事，会改变卡片标题并使用专属问候。
type occasion struct {
	title    string // 卡片标题。
	label    string // 标题旁的说明。
	badge    string // 同一天还有更重要的事时，缩短成角标。
	greeting string
}

// occasionRules 按展示优先级排列，每条规则判断一种纪念日，不符合时返回 false。
// 新增纪念日时在这里加入一条规则。
var occasionRules = []func(reward.Rules, store.User, store.Record) (occasion, bool){
	birthday,
	totalDays,
	streakDays,
}

// occasions 返回当天全部值得纪念的事，按优先级排列。user 是签到后的数据。
func occasions(rules reward.Rules, user store.User, r store.Record) (list []occasion) {
	for _, rule := range occasionRules {
		if o, ok := rule(rules, user, r); ok {
			list = append(list, o)
		}
	}
	return list
}

func birthday(_ reward.Rules, user store.User, r store.Record) (occasion, bool) {
	if user.Birthday == "" || !strings.HasSuffix(r.Date, "-"+user.Birthday) {
		return occasion{}, false
	}
	return occasion{"生日纪念", "生日快乐", "生日", greeting.Birthday(reward.LevelOf(user.Affection).Rank)}, true
}

func totalDays(_ reward.Rules, user store.User, r store.Record) (occasion, bool) {
	switch r.Total {
	case 7, 30, 100, 365, 1000:
	default:
		return occasion{}, false
	}
	event := fmt.Sprintf("累计签到 %d 天", r.Total)
	return occasion{"签到纪念", event, fmt.Sprintf("%d天", r.Total), greeting.Milestone(reward.LevelOf(user.Affection).Rank, event)}, true
}

func streakDays(rules reward.Rules, user store.User, r store.Record) (occasion, bool) {
	if !rules.Milestone(r.Streak) {
		return occasion{}, false
	}
	event := fmt.Sprintf("连续签到 %d 天", r.Streak)
	return occasion{"连续相遇", event, fmt.Sprintf("连签%d天", r.Streak), greeting.Milestone(reward.LevelOf(user.Affection).Rank, event)}, true
}
