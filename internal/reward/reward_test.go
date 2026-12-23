package reward

import "testing"

var defaults = Rules{CoinMin: 50, CoinMax: 100, LevelPercent: 5, StepDays: 7, StreakCoins: 10, StreakCoinsMax: 50, StreakAffection: 10, StreakAffectionMax: 50}

func TestApply(t *testing.T) {
	base := Reward{Coins: 73, Affection: 80}
	for _, tc := range []struct {
		name              string
		streak, affection int64
		boosted           bool
		want              Reward
	}{
		{"first day", 1, 0, false, Reward{73, 80}},
		{"first step", 7, 999, false, Reward{83, 90}},
		{"level bonus covers streak coins and rounds once", 14, 3000, false, Reward{102, 100}},
		{"streak bonus stops at the limit", 700, 14000, false, Reward{147, 130}},
		{"boost doubles affection only", 7, 0, true, Reward{83, 180}},
	} {
		if got := defaults.Apply(base, tc.streak, tc.affection, tc.boosted); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}
	for streak, want := range map[int64]bool{1: false, 7: true, 8: false, 35: true, 42: false} {
		if got := defaults.Milestone(streak); got != want {
			t.Errorf("Milestone(%d) = %v", streak, got)
		}
	}
}
