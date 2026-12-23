package card

import (
	"embed"
	"html/template"
	"io/fs"
	"strings"
)

//go:embed assets
var embedded embed.FS

var assets = must(fs.Sub(embedded, "assets"))

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// Theme 是一套签到卡样式。
type Theme struct {
	ID, Code, Name string
	Kicker, Seal   string // 四季主题的题签和印章，默认主题为空。
	Placeholder    string // 没有背景时画框里的文字。
}

// DefaultTheme 免费提供给所有用户。
const DefaultTheme = "default"

// Themes 按编号排列。编号沿用原版，01 至 03 预留给尚未移植的主题。
var Themes = []Theme{
	{DefaultTheme, "00", "米白", "", "", "今日画页"},
	{"spring", "04", "新柳", "新柳入卷 · 春日签到", "春册", "春山未远"},
	{"summer", "05", "荷风", "荷风送香 · 夏日签到", "夏册", "荷塘未满"},
	{"autumn", "06", "丹枫", "丹枫入卷 · 秋日签到", "秋册", "秋山未远"},
	{"winter", "07", "寒梅", "疏梅映雪 · 冬日签到", "冬册", "雪意未浓"},
}

// FindTheme 按 ID、编号或名称查找主题。
func FindTheme(value string) (Theme, bool) {
	for _, t := range Themes {
		if value == t.ID || value == t.Name || strings.TrimLeft(value, "0") == strings.TrimLeft(t.Code, "0") && value != "" {
			return t, true
		}
	}
	return Theme{}, false
}

// Seasonal 报告主题是否使用四季版式。
func (t Theme) Seasonal() bool { return t.Seal != "" }

// Drawing 返回四季主题的水墨插画。
func (t Theme) Drawing() (template.HTML, error) {
	data, err := fs.ReadFile(assets, t.ID+".svg")
	return template.HTML(data), err
}
