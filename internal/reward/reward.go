// Package reward 定义签到的奖励、关系等级、成就和加持规则。
//
// 本包只做计算，不读写数据库也不发消息。好感度以百分之一为单位保存，用 Points 转成展示文字。
package reward

import (
	"errors"
	"math"
	"math/rand/v2"

	"github.com/AlonaBot/AlonaBot/sdk/config"
)

// 每日基础好感度的范围，单位为百分之一。
const affectionMin, affectionMax = 50, 120

// Rules 是全局统一的奖励规则，由 Load 校验后使用。
type Rules struct {
	CoinMin, CoinMax                    int64
	LevelPercent                        int64 // 每级关系增加的金币百分比。
	StepDays                            int64 // 每连签多少天提升一次加成。
	StreakCoins, StreakCoinsMax         int64 // 每次提升的金币和上限。
	StreakAffection, StreakAffectionMax int64 // 每次提升的好感度和上限。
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
		StreakAffection: hundredths(c.Float("streak_affection_bonus")), StreakAffectionMax: hundredths(c.Float("streak_affection_bonus_max")),
	}
	const limit = 1_000_000 // 远离整数乘法溢出，也足够任何合理的经济设置。
	for _, v := range []int64{r.CoinMin, r.CoinMax, r.LevelPercent, r.StreakCoins, r.StreakCoinsMax, r.StreakAffection, r.StreakAffectionMax} {
		if v < 0 || v > limit {
			return r, errors.New("reward settings must be between 0 and 1000000")
		}
	}
	if r.CoinMin > r.CoinMax || r.StepDays < 1 {
		return r, errors.New("coin_min must not exceed coin_max and streak_step_days must be positive")
	}
	return r, nil
}

// hundredths 把配置中的小数好感度转成百分之一单位。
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
	gain := base.Affection + min(steps*r.StreakAffection, r.StreakAffectionMax)
	if boosted {
		gain *= BoostFactor
	}
	return Reward{Coins: coins, Affection: gain}
}

// Milestone 报告这一天的连签是否刚好提升了加成，加成都达到上限后不再提示。
func (r Rules) Milestone(streak int64) bool {
	step := streak / r.StepDays
	return streak%r.StepDays == 0 && ((step-1)*r.StreakCoins < r.StreakCoinsMax && r.StreakCoins > 0 ||
		(step-1)*r.StreakAffection < r.StreakAffectionMax && r.StreakAffection > 0)
}
