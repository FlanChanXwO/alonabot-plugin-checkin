package shop

import (
	"testing"

	"github.com/shitianyaa/alonabot-plugin-checkin/internal/store"
)

// 当天签到后购买从次日生效，有效期内顺延，过期后重新开始。
func TestExtendBoost(t *testing.T) {
	user := store.User{LastDate: "2026-12-01"}
	for _, tc := range []struct {
		today       string
		days        int
		from, until string
	}{
		{"2026-12-01", 1, "2026-12-02", "2026-12-02"},
		{"2026-12-01", 3, "2026-12-02", "2026-12-05"},
		{"2026-12-10", 7, "2026-12-10", "2026-12-16"},
	} {
		if user.BoostFrom, user.BoostUntil = extendBoost(user, tc.today, tc.days); user.BoostFrom != tc.from || user.BoostUntil != tc.until {
			t.Fatalf("%+v: %+v", tc, user)
		}
	}
}
