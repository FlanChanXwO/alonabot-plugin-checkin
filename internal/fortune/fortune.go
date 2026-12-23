// Package fortune 生成今日运势，同一用户同一天的结果固定。
package fortune

import (
	"crypto/sha256"
	"math/rand/v2"
)

// Fortune 是一天的运势，Good 和 Bad 是适合与不适合做的事。
type Fortune struct {
	Level, Good, Bad, Comment string
}

// levels 是全部运势，weight 是相对概率。
var levels = []struct {
	name    string
	weight  int
	comment string
}{
	{"大吉", 15, "想做的事尽管去做，今天站在你这边。"},
	{"中吉", 25, "顺着自己的步调走，好事会慢慢靠近。"},
	{"小吉", 25, "留意身边的小惊喜，它们不会大声打招呼。"},
	{"吉", 20, "平稳也是一种好运，适合把手头的事收个尾。"},
	{"末吉", 10, "好运还在路上，先给自己泡杯热茶吧。"},
	{"凶", 5, "今天慢一点就好，睡一觉霉运就走了。"},
}

// good 和 bad 是宜忌的候选。增减候选会改变所有人当天的结果。
var good = []string{
	"整理房间", "早点休息", "尝试新店", "给朋友发消息", "散步", "读几页书", "听老歌", "喝热饮", "写日记", "收藏好图",
	"学点新东西", "晒太阳", "抽卡", "认真吃早餐", "清理待办", "拍张照片",
}

var bad = []string{
	"熬夜", "冲动消费", "空腹喝咖啡", "拖延", "翻旧账", "久坐不动", "忘带钥匙", "和人较真", "连续刷手机", "立下大计划",
	"跳过午饭", "边走边看屏幕", "赶末班车", "暴饮暴食", "临时改主意", "淋雨",
}

// Of 返回用户在指定日期的运势。
func Of(user, date string) Fortune {
	seed := sha256.Sum256([]byte("fortune\x00" + date + "\x00" + user))
	r := rand.New(rand.NewChaCha8(seed))
	f := Fortune{Good: good[r.IntN(len(good))], Bad: bad[r.IntN(len(bad))]}
	total := 0
	for _, l := range levels {
		total += l.weight
	}
	n := r.IntN(total)
	for _, l := range levels {
		if n -= l.weight; n < 0 {
			f.Level, f.Comment = l.name, l.comment
			break
		}
	}
	return f
}
