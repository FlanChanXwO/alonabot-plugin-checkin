package shop

import "github.com/shitianyaa/alonabot-plugin-checkin/internal/store"

// product 是可以用 /签到商店 名称 数量 购买的一种商品。
//
// 新增商品时实现这个接口并加入 products，列表、扣款、断线续单和回复由 shop 统一处理。
// 具体步骤见 docs/extending.md。
type product interface {
	// name 是命令中使用的商品名称。
	name() string
	// listing 返回商店列表中的说明，每项占一行。
	listing() []string
	// quote 检查数量并给出这次购买，数量不合适时返回 chat.Notice。用户没有填写数量时 amount 为 0。
	quote(user, today string, amount int64) (purchase, error)
	// result 描述购买后的状态，u 是发货后的用户数据。
	result(u store.User, today string) string
}

// products 按商店列表中的顺序排列。
var products = []product{boost{}}

func findProduct(name string) (product, bool) {
	for _, item := range products {
		if item.name() == name {
			return item, true
		}
	}
	return nil, false
}
