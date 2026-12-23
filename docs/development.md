# 开发与验证

## 准备环境

需要 Go（版本见 `go.mod`）。脚本使用 `sh`，Windows 上可以在 Git Bash 中运行。

```sh
sh scripts/setup.sh
```

它会下载依赖，并把与 SDK 同版本的 `alonabot` 放到 `.tools/`。加上 `--hooks` 还会启用提交前检查，需要先安装 [pre-commit](https://pre-commit.com)。

## 常用命令

| 命令 | 用途 |
| --- | --- |
| `sh scripts/dev.sh` | 在终端里和插件对话，改动代码后自动重新加载 |
| `sh scripts/check.sh` | 提交前的全部检查，与 CI 相同 |
| `sh scripts/test.sh -race` | 运行测试并检查并发问题 |
| `sh scripts/build.sh` | 构建当前平台的插件，放在 `bin/` |
| `sh scripts/package.sh` | 打包当前平台的安装包 |
| `sh scripts/alonabot.sh test .` | 离线加载插件，列出登记的命令和任务 |

联动调试时把另外两个插件的目录加在后面：

```sh
sh scripts/dev.sh ../alonabot-plugin-wallet ../alonabot-plugin-pixiv
```

## 查看卡片效果

需要带 Chromium 的 [htmlrender](https://github.com/AlonaBot/htmlrender) 渲染服务，并在 AlonaBot 中配置。轻量引擎不支持四季主题的插画。配置后发送 `/签到主题 查看 04` 可以直接预览主题，发送 `/签到日历` 查看日历。

## 测试

测试覆盖奖励计算、连签和断签、每天只结算一次、订单只发一次货、加持日期、分会话排行和背景去重。规则写成不依赖命令上下文的函数后，可以像 `internal/checkin/settle_test.go` 那样直接测试。只在本机使用的测试以 `_local_test.go` 结尾，Git 会忽略。

## 发布

1. 更新 `plugin.yaml` 的 `version`。
2. 把 `CHANGELOG.md` 顶部的 `## Unreleased` 改为 `## v版本号`。
3. 合并到 `main` 后，推送同名标签，例如 `v0.1.0`。

发布工作流会重新运行检查，核对标签与版本，打包五个平台并创建 GitHub Release。
