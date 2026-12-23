package card

import (
	"embed"
	"html/template"
	"io/fs"
	"strings"
)

// embedded 是主题样式、插画和字体。
//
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
	ID, Code, Name string // ID 会随购买记录保存，发布后不要改名。
	Kicker, Seal   string // 四季版式的题签和印章，使用普通版式时为空。
	Placeholder    string // 没有背景时画框里的文字。
}

// DefaultTheme 免费提供给所有用户。
const DefaultTheme = "default"

// Themes 按编号排列。编号沿用原版，01 至 03 预留给尚未移植的主题。
// 新增主题的步骤见 docs/extending.md。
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

// ThemeOrDefault 返回用户使用的主题，没有设置或主题已不存在时返回默认主题。
func ThemeOrDefault(id string) Theme {
	if t, ok := FindTheme(id); ok {
		return t
	}
	return Themes[0]
}

// Seasonal 报告主题是否使用四季版式。
func (t Theme) Seasonal() bool { return t.Seal != "" }

// Styled 报告主题是否有自己的样式 assets/<ID>.css，默认主题直接使用版式的样式。
func (t Theme) Styled() bool { return t.ID != DefaultTheme }

// Drawing 返回四季主题的水墨插画。
func (t Theme) Drawing() (template.HTML, error) {
	data, err := fs.ReadFile(assets, t.ID+".svg")
	return template.HTML(data), err
}
