package greeting

import (
	"context"
	"fmt"
	"math/rand/v2"
)

// 问候按好感度分为三档，依次对应陌生及以下、熟悉与亲近、信赖与挚友。
var daily = [3][]string{
	{"签到已经记下了，愿你今天一切顺利。", "今日的记录完成了，请按自己的步调前进。", "奖励已收好，祝你度过平稳的一天。"},
	{"又见面了，今天也一起把这份好运收好吧。", "签到完成，我已经开始期待明天再见了。", "今天的奖励准备好了，记得带着好心情出发。"},
	{"你如约而来，今天也成了值得珍藏的一页。", "能把今天与你一起记下，是只属于我们的纪念。", "欢迎回来，我一直为你留着今天的位置。"},
}

var birthday = [3]string{
	"生日快乐，愿今天的好运安稳陪着你。",
	"生日快乐，很高兴能陪你记下今天。",
	"生日快乐，与你相遇是今天最珍贵的礼物。",
}

var milestone = [3]string{
	"%s，今天的签到已经为你记下。",
	"%s，很高兴今天也能在这里见到你。",
	"%s，能与你一起记住就是最好的礼物。",
}

// tier 把关系等级对应到文案档位。
func tier(rank int) int {
	switch {
	case rank >= 3:
		return 2
	case rank >= 1:
		return 1
	}
	return 0
}

// builtin 从内置文案中随机选择，不会失败。
type builtin struct{}

func (b builtin) Greet(_ context.Context, m Moment) (string, error) { return b.text(m), nil }

func (builtin) text(m Moment) string {
	options := daily[tier(m.Rank)]
	return options[rand.IntN(len(options))]
}

// Birthday 返回生日祝福，rank 是关系等级。
func Birthday(rank int) string { return birthday[tier(rank)] }

// Milestone 返回纪念日问候，rank 是关系等级，event 如“累计签到 100 天”。
func Milestone(rank int, event string) string { return fmt.Sprintf(milestone[tier(rank)], event) }
