package background

import (
	"context"
	"io"
	"log/slog"
	"math/rand/v2"
	"slices"

	"github.com/AlonaBot/AlonaBot/sdk/media"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/day"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// online 使用画境拾珍提供的全年龄竖图。作品是否允许展示由画境拾珍按当前会话的设置判断。
type online struct {
	store   store.Store
	session string
	tags    []string // 每项是一次搜索的关键词。
}

// ForCheckIn 优先沿用当天已保存的作品。该作品不符合当前会话的规则时临时换一张，
// 但保留用户原来的那张，回到原会话仍能看到。
func (s online) ForCheckIn(ctx context.Context, r store.Record) (Image, error) {
	if r.Background != nil {
		if i, err := request(ctx, artwork.Request{Previous: r.Background}); err == nil {
			return i, nil
		}
		return s.pick(ctx)
	}
	i, err := s.pick(ctx)
	if err != nil {
		return Image{}, err
	}
	r.Background = i.Artwork
	if err := s.store.SaveBackground(ctx, r); err != nil {
		slog.Warn("Could not save the background, a resent card may show another one", "error", err)
	}
	return i, nil
}

// ForMonth 使用当月最近一次签到的作品，按当前会话的规则重新核对。
func (s online) ForMonth(ctx context.Context, records []store.Record) (Image, error) {
	for _, r := range slices.Backward(records) {
		if r.Background != nil {
			return request(ctx, artwork.Request{Previous: r.Background})
		}
	}
	return Image{}, nil
}

func (s online) Next(ctx context.Context, r store.Record) (Image, error) {
	if r.Background == nil {
		return s.pick(ctx)
	}
	return s.pick(ctx, r.Background.PID)
}

func (s online) Release(ctx context.Context, i Image) error {
	return s.store.ReleaseBackground(ctx, s.session, i.Artwork.PID)
}

// pick 随机排列关键词并逐个尝试，都没有结果时不限关键词再找一次。
// 会话今天和昨天用过的作品以及 exclude 会被跳过，选中的作品随即被会话占用。
func (s online) pick(ctx context.Context, exclude ...string) (Image, error) {
	tags := slices.Clone(s.tags)
	rand.Shuffle(len(tags), func(i, j int) { tags[i], tags[j] = tags[j], tags[i] })
	tags = append(tags, "")
	today := day.Today()
	for {
		used, err := s.store.UsedBackgrounds(ctx, s.session, today)
		if err != nil {
			return Image{}, err
		}
		i, err := request(ctx, artwork.Request{Tags: tags[0], Exclude: append(used, exclude...)})
		if err != nil {
			if len(tags) == 1 || ctx.Err() != nil {
				return Image{}, err
			}
			slog.Info("No background for a tag, trying the next one", "tag", tags[0], "error", err)
			tags = tags[1:]
			continue
		}
		// 同时签到的其他用户可能刚占用了同一张，此时重新选。
		claimed, err := s.store.ClaimBackground(ctx, s.session, i.Artwork.PID, today)
		if err != nil {
			return Image{}, err
		}
		if claimed {
			return i, nil
		}
	}
}

// request 向画境拾珍要一张作品并读出图片内容。
func request(ctx context.Context, in artwork.Request) (Image, error) {
	out, err := artwork.Get.Call(ctx, in)
	if err != nil {
		return Image{}, err
	}
	f, err := media.Open(ctx, message.MediaSource{MediaRef: out.Media})
	if err != nil {
		return Image{}, err
	}
	defer f.Close()
	content, err := io.ReadAll(f)
	if err != nil {
		return Image{}, err
	}
	return Image{Content: content, Artwork: &out.Artwork}, nil
}
