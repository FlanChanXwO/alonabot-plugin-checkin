package fortune

import (
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
)

// Register 登记运势命令。
func Register(p *sdk.Plugin) {
	p.Command("今日运势").Description("查看自己今天的运势").Handle(func(c *sdk.CommandContext) error {
		f := Of(c.User(), day.Today())
		return c.Reply(fmt.Sprintf("今日运势：%s\n宜：%s\n忌：%s\n%s", f.Level, f.Good, f.Bad, f.Comment))
	})
}
