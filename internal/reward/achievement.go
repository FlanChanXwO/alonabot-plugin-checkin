package reward

import "fmt"

// Achievement 是达到条件后解锁的成就，名称同时用作称号。
type Achievement struct {
	Title        string
	Total        int64 // 累计签到天数条件，0 表示不限。
	Streak       int64 // 连续签到天数条件，0 表示不限。
	Requirements string
}

// Achievements 按解锁难度排列。新增成就只需在这里加一行，查看、佩戴和卡片进度会自动支持。
var Achievements = []Achievement{
	{"初见旅人", 1, 0, "累计签到 1 天"},
	{"七日同行", 0, 7, "连续签到 7 天"},
	{"月下常客", 30, 0, "累计签到 30 天"},
	{"百日珍藏", 100, 0, "累计签到 100 天"},
	{"周年相守", 365, 0, "累计签到 365 天"},
	{"千日物语", 1000, 0, "累计签到 1000 天"},
}

// Unlocked 根据累计天数和最长连签判断是否已解锁。
func (a Achievement) Unlocked(total, bestStreak int64) bool {
	return total >= a.Total && bestStreak >= a.Streak
}

// NextAchievement 说明下一个未解锁的成就和差距。streak 是当前连签，bestStreak 是最长连签。
func NextAchievement(total, streak, bestStreak int64) string {
	for _, a := range Achievements {
		if a.Unlocked(total, bestStreak) {
			continue
		}
		if a.Streak > 0 {
			return fmt.Sprintf("%s · 连签还差 %d 天", a.Title, a.Streak-streak)
		}
		return fmt.Sprintf("%s · 还差 %d 天", a.Title, a.Total-total)
	}
	return "全部成就已解锁"
}
