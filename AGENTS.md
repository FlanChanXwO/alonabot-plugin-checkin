# 签到插件开发入口

AlonaBot 每日签到插件，包含签到卡、好感度、商店、成就、日历和排行。可以联动钱包和画境拾珍，没有它们也能使用。使用者说明见 [README](README.md)。

## 按任务查阅

| 任务 | 先读 | 修改位置 |
| --- | --- | --- |
| 了解代码如何分工 | [架构](docs/architecture.md) | |
| 新增一项独立功能 | [扩展指南](docs/extending.md#新增一项功能) | `internal/<功能>/`、`plugin.go` |
| 新增商品 | [扩展指南](docs/extending.md#新增商品) | `internal/shop/` |
| 新增主题 | [扩展指南](docs/extending.md#新增主题) | `internal/card/` |
| 新增背景或问候来源 | [扩展指南](docs/extending.md#新增背景来源) | `internal/background/`、`internal/greeting/` |
| 新增成就、纪念日、排行、运势或头像平台 | [扩展指南](docs/extending.md#只需加一行的内容) | 对应的列表 |
| 修改奖励规则 | [架构](docs/architecture.md#一次签到的过程) | `internal/reward/`、`internal/checkin/settle.go` |
| 修改数据表 | [扩展指南](docs/extending.md#修改数据表) | `internal/store/` |
| 准备环境、调试、发布 | [开发与验证](docs/development.md) | `scripts/` |
| 提交代码 | [参与开发](CONTRIBUTING.md) | |

编写插件时使用 `alonabot-plugin` 和 `alonabot-engineering` 技能，[安装方法](CONTRIBUTING.md#配合-ai-工具开发)。没有技能时按本仓库文档执行。

## 规则

1. 每个功能一个包，提供 `Register` 登记自己的命令。`plugin.go` 只创建依赖和调用 `Register`。
2. 命令处理函数读取参数并回复。奖励、商品和日期等规则写成不依赖命令上下文的函数，方便测试和复用。
3. SQL、事务和数据表只写在 `internal/store`。它不引用功能包，需要在事务内计算时由调用方传入函数。
4. 花金币的功能都通过 `shop.buy` 完成，不要直接调用钱包扣款，否则中断后可能重复扣款或漏发。
5. 结算先于出图。取图、渲染、问候或钱包出错都不能让签到失败。
6. 日期使用 `internal/day`，不要直接用 `time.Now()` 判断是哪一天。
7. 每个包有包注释，导出的类型、函数和含义不明显的字段都要有注释，写清单位、零值和失败后的状态。
8. 注释、文档和回复用简体中文，日志用英文。只提供中文，不添加 `i18n` 目录。
9. 接口、抽象和配置在真正出现第二种情况时再加。不写兜底分支、重试或上限来应对没有发生过的问题。

## 验证

改完运行 `sh scripts/check.sh`，它包含格式、依赖方向、静态检查、测试和插件检查。涉及并发时再运行 `sh scripts/test.sh -race`。修改卡片样式后要看实际渲染的图片，步骤见[开发与验证](docs/development.md#查看卡片效果)。只改文档时检查链接即可。

提交、推送、开 PR 和发布需要仓库所有者明确同意。
