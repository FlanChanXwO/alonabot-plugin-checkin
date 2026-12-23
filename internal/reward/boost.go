package reward

import "fmt"

// BoostFactor 是加持期间好感度收益的倍数。
const BoostFactor = 2

// BoostText 说明起止日期为 from 和 until 的加持在 today 的状态。
func BoostText(from, until, today string) string {
	switch {
	case until < today:
		return "无"
	case from > today:
		return fmt.Sprintf("%s 起生效，至 %s", from, until)
	}
	return "生效中，至 " + until
}
