# 扩展指南

## 只需加一行的内容

下面的内容都是一张列表，加一项就会自动出现在命令、卡片和提示中。

| 内容 | 位置 | 说明 |
| --- | --- | --- |
| 成就和称号 | `internal/reward/achievement.go` 的 `Achievements` | 按累计天数或连签天数解锁 |
| 关系等级 | `internal/reward/level.go` 的 `levels` | 相邻两档首尾相接 |
| 纪念日 | `internal/checkin/occasion.go` 的 `occasionRules` | 写一个判断函数，靠前的优先显示 |
| 排行 | `internal/ranking/ranking.go` 的 `boards` | 先在 `internal/store/rankings.go` 增加查询 |
| 加持的天数和价格 | `internal/shop/boost.go` 的 `boostOptions` | 同时更新 `quote` 中的提示文字 |
| 运势和宜忌 | `internal/fortune/fortune.go` | 会改变所有人当天的结果 |
| 内置问候 | `internal/greeting/builtin.go` | 按关系分为三档 |
| 支持头像的平台 | `internal/checkin/avatar.go` 的 `avatarAddresses` | 键是适配器 ID |

## 新增商品

以立即增加好感度的礼盒为例。

先在 `internal/store/orders.go` 写发货方式，它会与关闭订单在同一事务内执行：

```go
// GrantAffection 增加好感度，amount 以百分之一为单位。
func GrantAffection(user string, amount int64) Delivery {
	return func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO users (user, affection) VALUES (?, ?) ON CONFLICT (user) DO UPDATE SET affection = affection + excluded.affection", user, amount)
		return err
	}
}
```

再新建 `internal/shop/gift.go`：

```go
package shop

import (
	"fmt"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

const (
	giftPrice     = 300
	giftAffection = 200 // 以百分之一为单位，即 2.00。
)

// gift 是立即增加好感度的礼盒。
type gift struct{}

func (gift) name() string { return "礼盒" }

func (gift) listing() []string {
	return []string{fmt.Sprintf("/签到商店 礼盒 · 好感度 +%s · 价格 %d", reward.Points(giftAffection), giftPrice)}
}

func (gift) quote(user, _ string, amount int64) (purchase, error) {
	if amount != 0 {
		return purchase{}, chat.Notice("礼盒每次购买一个，不需要填写数量。")
	}
	return purchase{
		user: user, product: "gift", reason: "购买好感礼盒", price: giftPrice,
		deliver: store.GrantAffection(user, giftAffection),
	}, nil
}

func (gift) result(u store.User, _ string) string {
	return "好感度：" + reward.Points(u.Affection)
}
```

最后加入 `internal/shop/product.go` 的列表：

```go
var products = []product{boost{}, gift{}}
```

列表展示、余额检查、扣款、断线续单和回复都不需要另外处理。

需要自己的命令时（例如主题和刷新背景），在 `internal/shop` 写处理函数，组成 `purchase` 后调用 `h.buy`。不要直接调用钱包扣款。

## 新增主题

编号 `01` 至 `03` 预留给原版的浅蓝、红黑和黄黑。

1. 在 `internal/card/theme.go` 的 `Themes` 加一项。
2. 在 `internal/card/assets/` 新建 `<ID>.css`，它在版式的样式之后加载，用来覆盖颜色变量。
3. 发送 `/签到主题 查看 编号` 检查效果，注意长昵称、长标题和没有背景的情况。

| 版式 | 怎样使用 | 样式参考 |
| --- | --- | --- |
| 普通 | `Kicker` 和 `Seal` 留空 | `default.css` 开头的变量 |
| 四季 | 填写 `Kicker` 和 `Seal`，另外提供 `<ID>.svg` 插画 | `spring.css`、`spring.svg` |

例如普通版式的浅蓝主题：

```go
{"blue", "01", "浅蓝", "", "", "今日画页"},
```

```css
:root {
  --paper: #e6f0f7;
  --paper-deep: #cfe0ec;
  --ink: #22323d;
  --rust: #3f7397;
}
```

需要全新的版式时，在 `card.html` 增加分支，并在 `Theme` 中用字段说明使用哪种版式。

## 新增背景来源

以从本机目录随机选图为例，新建 `internal/background/folder.go`：

```go
package background

import (
	"context"
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// folder 从目录中随机选择一张图片，每次可能不同。
type folder struct{ path string }

func (s folder) ForCheckIn(context.Context, store.Record) (Image, error) { return s.pick() }

func (s folder) ForMonth(context.Context, []store.Record) (Image, error) { return s.pick() }

func (s folder) pick() (Image, error) {
	files, err := filepath.Glob(filepath.Join(s.path, "*.jpg"))
	if err != nil {
		return Image{}, err
	}
	if len(files) == 0 {
		return Image{}, errors.New("the background folder has no jpg files")
	}
	content, err := os.ReadFile(files[rand.IntN(len(files))])
	return Image{Content: content}, err
}
```

再完成两处登记：

1. 在 `background.New` 增加一个分支：`case "folder": return folder{path: cfg.String("background_folder")}, nil`。
2. 在 `plugin_config_schema.json` 的 `background_mode` 增加选项，并添加 `background_folder` 字段。

签到卡和日历会自动使用新来源，取图失败时改用主题画框。`/刷新背景` 会保存作品信息，因此只有返回 `Image.Artwork` 的来源才应实现 `Replacer`。

## 新增问候来源

在 `internal/greeting` 实现 `source`，并在 `newSource` 增加分支，再更新 `greeting_mode` 的选项。返回错误时会自动改用内置文案。需要更多签到信息时，在 `Moment` 增加字段，由 `internal/checkin/card.go` 的 `greet` 填写。

## 新增一项功能

以显示累计天数的命令为例，新建 `internal/total/total.go`：

```go
// Package total 展示用户累计签到的天数。
package total

import (
	"fmt"

	"github.com/AlonaBot/AlonaBot/sdk"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// Register 登记累计天数命令。
func Register(p *sdk.Plugin) {
	p.Command("签到天数").Description("查看累计签到天数").Handle(show)
}

func show(c *sdk.CommandContext) error {
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	u, err := s.User(c, c.User())
	if err != nil {
		return err
	}
	return c.Reply(fmt.Sprintf("累计签到 %d 天。", u.Total))
}
```

1. 在 `plugin.go` 调用 `total.Register(p)`。
2. 在 `scripts/layers.txt` 写明它允许引用的包。
3. 需要金币时，像 `profile.New(coins)` 一样从 `plugin.go` 传入。需要全局配置时提供 `Load`，由 `OnStart` 调用。
4. 规则较多时放进同一个包的另一个文件，写成不依赖命令上下文的函数。
5. 两个功能需要同一段规则时，把它移到 `internal/reward` 这样的共用包，不要互相引用。

取图、渲染等可能超过 30 秒的步骤放进 `c.Continue`。

## 新增配置

1. 在 `plugin_config_schema.json` 添加字段，`description` 和 `hint` 直接写中文。允许每个会话单独设置时加上 `"profile": true`。
2. 会话配置在处理时用 `c.Config()` 读取。全局配置在功能的 `Load` 中读取并校验。`New` 执行时还不能读取配置。
3. 更新 README 的配置表。

## 修改数据表

在 `internal/store/migrations.go` 的 `Migrations` 末尾追加一项，`ID` 加 1。已经发布的迁移不能修改，否则已有用户的数据库不会更新。`User` 增加字段时，同时更新 `userColumns` 和 `scanUser`。
