// Package chat 提供各功能入口共用的会话能力，例如回复失败原因和发送图片。
// 业务规则不放在这里。
package chat

import (
	"cmp"
	"context"
	"errors"
	"log/slog"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/config"
	"github.com/AlonaBot/AlonaBot/sdk/errcode"
	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/send"
)

// Context 是命令、消息匹配和延续回调共有的会话能力。
type Context interface {
	context.Context
	User() string
	Session() string
	AdapterID() string
	Event() *message.Event
	Config() config.Config
	Reply(string, ...message.Segment) error
	Send(message.Content, ...send.Options) (*message.SendResult, error)
}

// Starter 还能登记一个延续回调。取图和渲染可能超过普通处理期限，应放进延续中执行。
type Starter interface {
	Context
	Continue(func(*sdk.ContinuationContext) error) error
}

// Notice 是可以直接展示给用户的失败原因，业务代码把它作为 error 返回。
type Notice string

func (n Notice) Error() string { return string(n) }

// Answer 把 Notice 作为回复发出，其他错误原样返回，由框架记录。
func Answer(c Context, err error) error {
	if n, ok := errors.AsType[Notice](err); ok {
		return c.Reply(string(n))
	}
	return err
}

// DisplayName 返回用户昵称，平台没有提供时返回平台用户 ID。
func DisplayName(c Context) string {
	actor := c.Event().Actor
	return cmp.Or(actor.DisplayName, actor.ExternalUserID)
}

// SendImage 发送图片和说明文字。err 是制作图片时的错误，制作或上传失败时改发 fallback。
func SendImage(c Context, caption string, image []byte, err error, fallback string) error {
	var segment message.ImageSegment
	if err == nil {
		segment, err = media.Image(c, image)
	}
	if err != nil {
		if c.Err() != nil {
			return c.Err()
		}
		// 没有配置渲染服务属于正常用法，不记警告。
		if e, ok := errors.AsType[*errcode.Error](err); !ok || e.Code != errcode.FailedPrecondition {
			slog.Warn("Could not produce the image, sending text instead", "error", err)
		}
		return c.Reply(fallback)
	}
	chain := message.Chain{segment}
	if caption != "" {
		chain = message.Chain{message.Text(caption), segment}
	}
	_, err = c.Send(chain)
	return err
}
