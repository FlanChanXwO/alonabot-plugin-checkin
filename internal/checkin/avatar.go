package checkin

import (
	"log/slog"
	"net/url"

	"github.com/AlonaBot/AlonaBot/sdk/message"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/chat"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/webimage"
)

// avatarAddresses 是能公开取得头像的平台，键为适配器 ID，参数为平台用户 ID。
// 支持新平台时在这里登记，没有登记的平台显示昵称首字。
var avatarAddresses = map[string]func(user string) string{
	"alonabot-adapter-onebot11": func(user string) string {
		return "https://q1.qlogo.cn/g?b=qq&s=140&nk=" + url.QueryEscape(user)
	},
}

// avatar 返回当前用户的头像。平台不支持、配置关闭或下载失败时返回空。
func avatar(c chat.Context) []byte {
	address, ok := avatarAddresses[c.AdapterID()]
	if !ok || !c.Config().Bool("show_avatar") {
		return nil
	}
	_, user, err := message.ParseUID(c.User())
	if err != nil {
		return nil
	}
	content, err := webimage.Download(c, address(user))
	if err != nil {
		slog.Warn("Could not get the avatar, the card shows an initial", "error", err)
	}
	return content
}
