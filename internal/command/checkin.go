package command

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/AlonaBot/AlonaBot/sdk"
	"github.com/AlonaBot/AlonaBot/sdk/message"
	"github.com/shitianyaa/alonabot-plugin-pixiv/artwork"
	"github.com/shitianyaa/alonabot-plugin-wallet/wallet"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/card"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/fortune"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/greeting"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/link"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/reward"
	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// checkIn 先结算奖励，再制作卡片，因此取图和渲染失败不影响奖励。
func (h *Handler) checkIn(c starter) error {
	links, err := h.links(c)
	if err != nil {
		return err
	}
	s, err := store.Open(c)
	if err != nil {
		return err
	}
	user, record, created, err := s.CheckIn(c, c.User(), displayName(c), c.Session(), now(), links.Wallet, h.rules)
	if err != nil {
		return err
	}
	if links.Wallet {
		if err := pay(c, s, user.ID); err != nil {
			return err
		}
		if record, _, err = s.Record(c, user.ID, record.Date); err != nil {
			return err
		}
	}
	caption := ""
	if !created {
		caption = "今天已经签到过了，这是今天的签到卡。"
	}
	return c.Continue(func(next *sdk.ContinuationContext) error {
		return h.sendCard(next, s, user, record, links, nil, caption)
	})
}

func displayName(c chat) string {
	actor := c.Event().Actor
	return cmp.Or(actor.DisplayName, actor.ExternalUserID)
}

// occasion 是签到当天值得纪念的事。
type occasion struct {
	title, label, badge, greeting string
}

func (h *Handler) occasions(user store.User, r store.Record) []occasion {
	rank := reward.LevelOf(user.Affection).Rank
	var list []occasion
	if user.Birthday != "" && strings.HasSuffix(r.Date, "-"+user.Birthday) {
		list = append(list, occasion{"生日纪念", "生日快乐", "生日", greeting.Birthday(rank)})
	}
	switch r.Total {
	case 7, 30, 100, 365, 1000:
		event := fmt.Sprintf("累计签到 %d 天", r.Total)
		list = append(list, occasion{"签到纪念", event, fmt.Sprintf("%d天", r.Total), greeting.Milestone(rank, event)})
	}
	if h.rules.Milestone(r.Streak) {
		event := fmt.Sprintf("连续签到 %d 天", r.Streak)
		list = append(list, occasion{"连续相遇", event, fmt.Sprintf("连签%d天", r.Streak), greeting.Milestone(rank, event)})
	}
	return list
}

// sendCard 制作并发送签到卡。art 为刚取得的背景，为空时按会话配置获取。
func (h *Handler) sendCard(c chat, s store.Store, user store.User, r store.Record, links link.Links, art []byte, caption string) error {
	cfg := c.Config()
	theme, ok := card.FindTheme(user.Theme)
	if !ok {
		theme = card.Themes[0]
	}
	luck := fortune.Of(user.ID, r.Date)
	level := reward.LevelOf(user.Affection)
	day, err := time.Parse(store.DateLayout, r.Date)
	if err != nil {
		return err
	}
	view := card.Card{
		Theme: theme, Title: "今日签到", Date: r.Date + " · 星期" + string([]rune("日一二三四五六")[day.Weekday()]),
		Name: displayName(c), UserTitle: user.Title, Signature: cfg.String("bot_name"),
		Note:    fmt.Sprintf("运势%s · 宜%s · 忌%s", luck.Level, luck.Good, luck.Bad),
		Fortune: luck.Level, BestStreak: user.BestStreak,
		Affection: "+" + points(r.Affection), Streak: r.Streak, Total: r.Total,
		Value: points(user.Affection), Level: level.Name, Next: nextLevel(user.Affection), Progress: level.Progress(user.Affection),
		Milestone: nextAchievement(user), Artwork: art,
	}
	if r.Boosted {
		view.Boost = fmt.Sprintf("×%d", reward.BoostFactor)
	}
	occasions := h.occasions(user, r)
	if len(occasions) > 0 {
		view.Title, view.Event = occasions[0].title, occasions[0].label
	}
	if len(occasions) > 1 {
		view.Badge = occasions[1].badge
	}
	if r.Coins > 0 {
		view.Coins, view.Balance = fmt.Sprintf("+%d", r.Coins), balance(c, links, user.ID)
		if r.Pending {
			view.Coins += " 待补"
		}
	}

	// 问候、头像和背景互不依赖，同时获取。
	var group sync.WaitGroup
	group.Go(func() { view.Avatar = avatar(c) })
	group.Go(func() {
		if view.Greeting = r.Greeting; view.Greeting != "" {
			return
		}
		view.Greeting = greet(c, occasions, level.Rank)
		if err := s.SaveGreeting(c, r, view.Greeting); err != nil {
			slog.Warn("Could not save the greeting, a resent card may show another one", "error", err)
		}
	})
	background := r.Background
	group.Go(func() {
		if view.Artwork == nil {
			view.Artwork, background = h.background(c, s, r, links)
		}
	})
	group.Wait()
	if c.Err() != nil {
		return c.Err()
	}
	view.Credit = credit(background)

	image, err := view.Render(c)
	return sendImage(c, caption, image, err, strings.TrimSpace(caption+"\n"+cardText(view)))
}

func greet(c chat, occasions []occasion, rank int) string {
	if len(occasions) > 0 {
		return occasions[0].greeting
	}
	if c.Config().String("greeting_mode") == "hitokoto" {
		text, err := greeting.Hitokoto(c, c.Config().Strings("hitokoto_categories"))
		if err == nil {
			return text
		}
		slog.Warn("Could not get a hitokoto, using a built-in greeting", "error", err)
	}
	return greeting.Normal(rank)
}

// background 按会话配置取得背景。已有作品按当前会话的规则重新核对，
// 不可用时临时换一张，但保留用户原来的那张。
func (h *Handler) background(c chat, s store.Store, r store.Record, links link.Links) ([]byte, *artwork.Reference) {
	cfg := c.Config()
	switch cfg.String("background_mode") {
	case "custom":
		return customBackground(c, cfg.String("custom_background")), nil
	case "pixiv":
		if !links.Pixiv {
			return nil, nil
		}
	default:
		return nil, nil
	}
	if r.Background != nil {
		if ref, data, err := link.Artwork(c, artwork.Request{Previous: r.Background}); err == nil {
			return data, &ref
		}
	}
	ref, data, err := pickBackground(c, s)
	if err != nil {
		slog.Warn("Could not get a background, the card uses the theme frame", "error", err)
		return nil, nil
	}
	if r.Background == nil {
		r.Background = ref
		if err := s.SaveBackground(c, r); err != nil {
			slog.Warn("Could not save the background, a resent card may show another one", "error", err)
		}
	}
	return data, ref
}

// pickBackground 随机排列配置的关键词并逐个尝试，都没有结果时不限关键词再找一次。
// 会话今天和昨天用过的作品以及 exclude 会被跳过，选中的作品随即被占用。
func pickBackground(c chat, s store.Store, exclude ...string) (*artwork.Reference, []byte, error) {
	tags := slices.Clone(c.Config().Strings("background_tags"))
	rand.Shuffle(len(tags), func(i, j int) { tags[i], tags[j] = tags[j], tags[i] })
	tags = append(tags, "")
	day := today()
	for {
		used, err := s.UsedBackgrounds(c, c.Session(), day)
		if err != nil {
			return nil, nil, err
		}
		ref, data, err := link.Artwork(c, artwork.Request{Tags: tags[0], Exclude: append(used, exclude...)})
		if err != nil {
			if len(tags) == 1 || c.Err() != nil {
				return nil, nil, err
			}
			slog.Info("No background for a tag, trying the next one", "tag", tags[0], "error", err)
			tags = tags[1:]
			continue
		}
		// 同时签到的其他用户可能刚占用了同一张，此时重新选。
		claimed, err := s.ClaimBackground(c, c.Session(), ref.PID, day)
		if err != nil {
			return nil, nil, err
		}
		if claimed {
			return &ref, data, nil
		}
	}
}

func customBackground(ctx context.Context, source string) []byte {
	if source == "" {
		return nil
	}
	var data []byte
	var err error
	if strings.HasPrefix(source, "https://") {
		data, err = download(ctx, source)
	} else {
		data, err = os.ReadFile(source)
	}
	if err != nil {
		slog.Warn("Could not read the custom background", "error", err)
	}
	return data
}

// qqAdapter 的外部用户 ID 就是 QQ 号，可以直接取得公开头像。
const qqAdapter = "alonabot-adapter-onebot11"

func avatar(c chat) []byte {
	if c.AdapterID() != qqAdapter || !c.Config().Bool("show_avatar") {
		return nil
	}
	_, id, err := message.ParseUID(c.User())
	if err != nil {
		return nil
	}
	data, err := download(c, "https://q1.qlogo.cn/g?b=qq&s=140&nk="+url.QueryEscape(id))
	if err != nil {
		slog.Warn("Could not get the avatar, the card shows an initial", "error", err)
	}
	return data
}

// downloadTimeout 避免一张取不到的图片耗尽整张卡片的处理时间。
const downloadTimeout = 10 * time.Second

func download(ctx context.Context, address string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || !strings.HasPrefix(http.DetectContentType(data), "image/") {
		return nil, errors.New("server did not return an image: " + resp.Status)
	}
	return data, nil
}

func balance(ctx context.Context, links link.Links, user string) string {
	if links.Wallet {
		r, err := wallet.Balance.Call(ctx, wallet.BalanceRequest{User: user})
		if err == nil {
			return fmt.Sprint(r.Balance)
		}
		slog.Warn("Could not read the wallet balance", "error", err)
	}
	return "暂不可用"
}

// points 以两位小数显示好感度。
func points(v int64) string { return fmt.Sprintf("%.2f", float64(v)/100) }

func nextLevel(affection int64) string {
	next, ok := reward.Next(affection)
	if !ok {
		return "已达到最高关系"
	}
	return fmt.Sprintf("距离“%s”还需 %s", next.Name, points(next.From-affection))
}

func nextAchievement(u store.User) string {
	for _, a := range reward.Achievements {
		if a.Unlocked(u.Total, u.BestStreak) {
			continue
		}
		if a.Streak > 0 {
			return fmt.Sprintf("%s · 连签还差 %d 天", a.Title, a.Streak-u.Streak)
		}
		return fmt.Sprintf("%s · 还差 %d 天", a.Title, a.Total-u.Total)
	}
	return "全部成就已解锁"
}

func credit(ref *artwork.Reference) string {
	if ref == nil {
		return ""
	}
	return fmt.Sprintf("%s · %s · PID %s", ref.Title, ref.Author, ref.PID)
}

func cardText(v card.Card) string {
	lines := []string{v.Title + " · " + v.Date, v.Greeting}
	if v.Event != "" {
		lines = append(lines, v.Event)
	}
	gain := "好感度 " + v.Affection
	if v.Boost != "" {
		gain += "（" + v.Boost + " 加持）"
	}
	if v.Coins != "" {
		gain = fmt.Sprintf("金币 %s（余额 %s），", v.Coins, v.Balance) + gain
	}
	return strings.Join(append(lines, gain,
		fmt.Sprintf("连续 %d 天，累计 %d 天", v.Streak, v.Total),
		fmt.Sprintf("好感度 %s · %s，%s", v.Value, v.Level, v.Next),
		"下一成就："+v.Milestone,
		v.Note), "\n")
}
