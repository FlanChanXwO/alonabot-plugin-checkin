// Package reward 计算签到的连签、金币和好感度。好感度以百分之一为单位保存。
package reward

import (
	"errors"
	"math"
	"math/rand/v2"

	"github.com/AlonaBot/AlonaBot/sdk/config"
)

// 每日基础好感度的范围，单位为百分之一。
const affectionMin, affectionMax = 50, 120

// BoostFactor 是加持期间好感度收益的倍数。
const BoostFactor = 2

// Rules 是全局统一的奖励规则。
type Rules struct {
	CoinMin, CoinMax                int64
	LevelPercent                    int64
	StepDays                        int64
	StreakCoins, StreakCoinsMax     int64
	StreakAffection, StreakAffLimit int64
}

// Reward 是一次签到的收益。
type Reward struct {
	Coins, Affection int64
}

// Load 读取并校验奖励规则。
func Load(c config.Config) (Rules, error) {
	r := Rules{
		CoinMin: c.Int("coin_min"), CoinMax: c.Int("coin_max"), LevelPercent: c.Int("level_bonus_percent"),
		StepDays: c.Int("streak_step_days"), StreakCoins: c.Int("streak_coin_bonus"), StreakCoinsMax: c.Int("streak_coin_bonus_max"),
		StreakAffection: hundredths(c.Float("streak_affection_bonus")), StreakAffLimit: hundredths(c.Float("streak_affection_bonus_max")),
	}
	const limit = 1_000_000 // 远离整数乘法溢出，也足够任何合理的经济设置。
	for _, v := range []int64{r.CoinMin, r.CoinMax, r.LevelPercent, r.StreakCoins, r.StreakCoinsMax, r.StreakAffection, r.StreakAffLimit} {
		if v < 0 || v > limit {
			return r, errors.New("reward settings must be between 0 and 1000000")
		}
	}
	if r.CoinMin > r.CoinMax || r.StepDays < 1 {
		return r, errors.New("coin_min must not exceed coin_max and streak_step_days must be positive")
	}
	return r, nil
}

func hundredths(v float64) int64 { return int64(math.Round(v * 100)) }

// Draw 随机抽取当天的基础奖励。
func (r Rules) Draw() Reward {
	return Reward{
		Coins:     r.CoinMin + rand.Int64N(r.CoinMax-r.CoinMin+1),
		Affection: affectionMin + rand.Int64N(affectionMax-affectionMin+1),
	}
}

// Apply 在基础奖励上叠加连签、关系等级和加持。affection 是签到前的好感度。
func (r Rules) Apply(base Reward, streak, affection int64, boosted bool) Reward {
	steps := streak / r.StepDays
	coins := base.Coins + min(steps*r.StreakCoins, r.StreakCoinsMax)
	coins += coins * r.LevelPercent * int64(LevelOf(affection).Rank) / 100
	gain := base.Affection + min(steps*r.StreakAffection, r.StreakAffLimit)
	if boosted {
		gain *= BoostFactor
	}
	return Reward{Coins: coins, Affection: gain}
}

// Milestone 报告这一天的连签是否刚好提升了加成。
func (r Rules) Milestone(streak int64) bool {
	step := streak / r.StepDays
	return streak%r.StepDays == 0 && ((step-1)*r.StreakCoins < r.StreakCoinsMax && r.StreakCoins > 0 ||
		(step-1)*r.StreakAffection < r.StreakAffLimit && r.StreakAffection > 0)
}

// Level 是一档好感度关系，最高档的 To 为 0。
type Level struct {
	Name     string
	Rank     int // 金币加成的倍率。
	From, To int64
}

var levels = []Level{
	{"排斥", 0, -1000, 0},
	{"陌生", 0, 0, 1000},
	{"熟悉", 1, 1000, 3000},
	{"亲近", 2, 3000, 7000},
	{"信赖", 3, 7000, 14000},
	{"挚友", 4, 14000, 0},
}

// LevelOf 返回好感度所在的关系等级。
func LevelOf(affection int64) Level {
	for i := len(levels) - 1; i > 0; i-- {
		if affection >= levels[i].From {
			return levels[i]
		}
	}
	return levels[0]
}

// Next 返回下一档关系，最高档没有下一档。
func Next(affection int64) (Level, bool) {
	for _, l := range levels {
		if l.From > affection {
			return l, true
		}
	}
	return Level{}, false
}

// Progress 返回当前档内的进度百分比。
func (l Level) Progress(affection int64) int64 {
	if l.To <= l.From {
		return 100
	}
	return min(100, max(0, (affection-l.From)*100/(l.To-l.From)))
}

// Achievement 是达到条件后解锁的成就，名称同时用作称号。
type Achievement struct {
	Title        string
	Total        int64 // 累计签到天数条件，0 表示不限。
	Streak       int64 // 连续签到天数条件，0 表示不限。
	Requirements string
}

// Achievements 按解锁难度排列。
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
