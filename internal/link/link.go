// Package link 查找可以联动的其他插件。
package link

import (
	"context"
	"slices"

	"github.com/AlonaBot/AlonaBot/sdk/rpc"
)

// Available 报告提供 target 服务的插件是否已安装并启用，休眠的插件也算可用。
func Available(ctx context.Context, target string) (bool, error) {
	services, err := rpc.Discover(ctx, rpc.Filter{})
	return slices.ContainsFunc(services, func(s rpc.Descriptor) bool { return s.Target == target }), err
}
