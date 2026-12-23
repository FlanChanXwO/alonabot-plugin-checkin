// Package link 发现并调用钱包和画境拾珍。
package link

import (
	"context"
	"io"

	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/AlonaBot/AlonaBot/sdk/rpc"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"
)

// Links 记录当前可以联动的插件。停用和未安装的插件不会出现。
type Links struct {
	Wallet, Pixiv bool
}

// Discover 查找已启用的插件，休眠的插件也算可用。
func Discover(ctx context.Context) (Links, error) {
	services, err := rpc.Discover(ctx, rpc.Filter{})
	if err != nil {
		return Links{}, err
	}
	var l Links
	for _, s := range services {
		l.Wallet = l.Wallet || s.Target == wallet.BalanceTarget
		l.Pixiv = l.Pixiv || s.Target == artwork.Target
	}
	return l, nil
}

// Artwork 取得一张作品及其图片内容。
func Artwork(ctx context.Context, request artwork.Request) (artwork.Reference, []byte, error) {
	response, err := artwork.Get.Call(ctx, request)
	if err != nil {
		return artwork.Reference{}, nil, err
	}
	f, err := media.Open(ctx, message.MediaSource{MediaRef: response.Media})
	if err != nil {
		return artwork.Reference{}, nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	return response.Artwork, data, err
}
