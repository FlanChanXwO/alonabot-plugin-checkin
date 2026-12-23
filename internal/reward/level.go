package reward

import "fmt"

// Level 是一档好感度关系。From 和 To 是好感度范围，最高档没有上限，To 为 0。
type Level struct {
	Name     string
	Rank     int // 金币加成的倍率。
	From, To int64
}

// levels 按好感度从低到高排列，相邻两档首尾相接。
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

// Progress 返回当前档内的进度百分比，最高档固定为 100。
func (l Level) Progress(affection int64) int64 {
	if l.To <= l.From {
		return 100
	}
	return min(100, max(0, (affection-l.From)*100/(l.To-l.From)))
}

// Points 把好感度转成两位小数的展示文字。
func Points(affection int64) string { return fmt.Sprintf("%.2f", float64(affection)/100) }

// NextText 说明距离下一档关系还差多少好感度。
func NextText(affection int64) string {
	next, ok := Next(affection)
	if !ok {
		return "已达到最高关系"
	}
	return fmt.Sprintf("距离“%s”还需 %s", next.Name, Points(next.From-affection))
}
