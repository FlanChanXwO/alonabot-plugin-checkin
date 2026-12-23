// Package day 处理以北京时间划分的日期，结果与部署机器的时区无关。
package day

import "time"

// 日期在数据库、交易号和命令参数中统一使用的格式。
const (
	Layout      = "2006-01-02"
	MonthLayout = "2006-01"
)

// Beijing 是划分日期和展示时间使用的时区。
var Beijing = time.FixedZone("CST", 8*60*60)

// Now 返回北京时间。
func Now() time.Time { return time.Now().In(Beijing) }

// Today 返回北京时间的今天。
func Today() string { return Now().Format(Layout) }

// Add 对日期加减天数，date 须为 Layout 格式。
func Add(date string, days int) string {
	t, _ := time.Parse(Layout, date) // 日期都由插件自己生成，格式一定正确。
	return t.AddDate(0, 0, days).Format(Layout)
}
