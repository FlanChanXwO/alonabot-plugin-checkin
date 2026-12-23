<div align="center">

# 签到

AlonaBot 每日签到插件，带签到卡、好感度、连签奖励、今日运势、成就称号、日历、排行和主题商店。

![AlonaBot](https://img.shields.io/badge/AlonaBot-plugin-5865f2?style=flat-square)

</div>

## 快速开始

需要 AlonaBot 0.7.0 或更高版本。安装后发送 `/签到` 或直接发“签到”即可。

单独安装就能使用。想要完整体验，可以再配上：

| 搭配 | 效果 | 没有时 |
| --- | --- | --- |
| [htmlrender](https://github.com/AlonaBot/htmlrender) 渲染服务（需带 Chromium） | 图片签到卡、日历和主题预览 | 改发文字，奖励照常结算 |
| [画境拾珍](https://github.com/shitianyaa/alonabot-plugin-pixiv) | 每天一张竖图做背景，可以刷新 | 使用主题自带的画框 |
| [钱包](https://github.com/shitianyaa/alonabot-plugin-wallet) | 签到发金币，开放商店 | 不显示金币，签到和好感度正常 |

搭配的插件装好后自动生效，不需要额外设置。

## 指令

| 指令 | 说明 |
| --- | --- |
| `/签到` | 每天一次，重复发送会重发当天的签到卡 |
| `/签到状态` | 连签、好感度、加持、主题和余额 |
| `/签到成就`、`/签到称号 初见旅人` | 查看成就，佩戴已解锁的称号。`/签到称号 清除` 取下 |
| `/签到生日 06-15` | 设置生日，当天签到有专属祝福。`/签到生日 清除` 删除 |
| `/签到日历`、`/签到日历 2026-11` | 查看某个月的签到日历 |
| `/签到排行` | 本会话的排行，可选 `今日`、`月榜`、`连签`、`累计` |
| `/签到商店`、`/签到商店 加持 3` | 购买 1、3、7 天加持，期间签到获得的好感度翻倍 |
| `/签到主题`、`/签到主题 查看 04` | 主题列表，操作有 `查看`、`购买`、`切换` |
| `/刷新背景` | 更换当天的背景，找到新图后才扣费 |
| `/今日运势` | 今天的运势和宜忌，同一天结果不变 |

## 规则

- 按北京时间计算日期。同一平台的同一用户每天只结算一次，换群、换机器人账号都一样。
- 排行按会话分别统计。同一天在几个群发送 `/签到`，就进入几个群的排行，奖励仍只有一份。月榜、连签和累计只计在本群签到的日期。
- 同一会话今天和昨天用过的在线背景不会再次选中。
- 好感度分为排斥、陌生、熟悉、亲近、信赖、挚友六档，从熟悉开始逐级增加金币。
- 当天签到后购买的加持从次日生效，有效期内再次购买会顺延。
- 钱包暂时无法访问时签到照常完成，金币标记为待补，之后每小时及下次签到时自动补发，不会重复入账。
- 购买时如果钱包没有确认付款，重新购买会继续同一笔，不会重复扣款。

## 配置

下列各项可以在 [Profile](https://alonabot.github.io/docs/advanced/profiles) 中按会话单独设置。

| 字段 | 默认值 | 用途 |
| --- | --- | --- |
| `bot_name` | neko | 签到卡上的署名 |
| `background_mode` | pixiv | `pixiv` 使用画境拾珍，`custom` 使用自定义图片，`none` 只用主题画框 |
| `background_tags` | 空列表 | 在线背景关键词，随机排列后逐项尝试，都没有结果时从全年龄图库随机。同一项内用空格分隔的词需同时匹配。想要更稳妥的画面可以填 `風景` |
| `custom_background` | 空 | Core 所在机器上的图片绝对路径，或 HTTPS 图片地址 |
| `greeting_mode` | hitokoto | `hitokoto` 使用[一言](https://hitokoto.cn)，`local` 使用内置文案 |
| `hitokoto_categories` | 空 | 一言类型，不选则随机 |
| `show_avatar` | 开启 | 显示 QQ 头像，其他平台显示昵称首字 |

经济规则由所有会话共用。

| 字段 | 默认值 | 用途 |
| --- | --- | --- |
| `wallet_enabled` | 开启 | 关闭后不发金币，商店不可用 |
| `coin_min`、`coin_max` | 50、100 | 每日基础金币范围 |
| `level_bonus_percent` | 5 | 每级好感度增加的金币百分比 |
| `streak_step_days` | 7 | 每连签多少天提升一次加成 |
| `streak_coin_bonus`、`streak_coin_bonus_max` | 10、50 | 每次提升的金币和上限 |
| `streak_affection_bonus`、`streak_affection_bonus_max` | 0.1、0.5 | 每次提升的好感度和上限 |
| `theme_price` | 1500 | 主题价格 |
| `background_refresh_price` | 100 | 刷新背景的价格 |

在线背景的分级、屏蔽词、AI 和漫画过滤由画境拾珍在当前会话的设置决定。

## 本地开发

```sh
go test ./...
alonabot check
alonabot build
```

发布时更新 `plugin.yaml` 的版本号和 [更新日志](CHANGELOG.md)，再推送同名标签（如 `v0.1.0`）。

签到卡使用[霞鹜文楷](https://github.com/lxgw/LxgwWenKai-Lite)，许可证见 [OFL.txt](internal/card/assets/OFL.txt)。
