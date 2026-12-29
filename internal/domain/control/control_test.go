package control

import (
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
)

// FR-070.
func TestTheClasses(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		minutes, seconds int
		want             Class
	}{
		{90, 30, Classical}, {60, 0, Classical}, {30, 30, Classical}, {59, 0, Rapid}, {25, 10, Rapid}, {15, 10, Rapid},
		{15, 0, Rapid}, {10, 5, Rapid}, {10, 0, Blitz}, {5, 3, Blitz}, {3, 2, Blitz}, {3, 0, Blitz}, {2, 2, Blitz},
		{2, 1, Bullet}, {2, 0, Bullet}, {1, 0, Bullet},
	} {
		if got := Of(added(c.minutes, c.seconds)); got != c.want {
			t.Errorf("%d + %d is %s, want %s", c.minutes, c.seconds, got.Name(), c.want.Name())
		}
	}
	if Of(Offered[0]) != Untimed || Untimed.Name() != "No clock" || Bullet.Name() != "Bullet" {
		t.Error("a game without a clock has a class of time")
	}
	if len(Offered) != 7 || Offered[1].Base != 90*time.Minute || Offered[6].Extra != 2*time.Second {
		t.Errorf("offered are %v", Offered)
	}
}

// FR-071: 5 + 3 starts at 5:03; 10 s used leave 4:53, then 4:56 for the next move.
func TestTimeAddedBeforeAMove(t *testing.T) {
	t.Parallel()
	s := Offered[5]
	left := s.Start(2)
	if gameclock.Shown(left[0]) != "5:03" || left[0] != left[1] {
		t.Errorf("it starts with %v", left)
	}
	if got := gameclock.Shown(s.Now(left[0], 10*time.Second)); got != "4:53" {
		t.Errorf("10 s leave %s", got)
	}
	if after, _, out := s.Spent(left[0], 10*time.Second, 0); out || gameclock.Shown(after) != "4:56" {
		t.Errorf("the next move begins with %v", after)
	}
}

// FR-072.
func TestADelay(t *testing.T) {
	t.Parallel()
	s := Late(5*time.Minute, 3*time.Second)
	for took, want := range map[time.Duration]string{2 * time.Second: "5:00", 10 * time.Second: "4:53"} {
		if after, _, _ := s.Spent(s.Start(2)[0], took, 0); gameclock.Shown(after) != want {
			t.Errorf("%v leave %v, want %s", took, after, want)
		}
	}
}

// FR-070 and FR-082.
func TestATimeOfOnesOwn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ base, extra, wantBase, wantExtra time.Duration }{
		{0, -time.Second, Least, 0},
		{time.Duration(1) << 62, time.Hour, Most, Longest},
		{7 * time.Minute, 4 * time.Second, 7 * time.Minute, 4 * time.Second},
	} {
		if s := Own(c.base, c.extra); s.Base != c.wantBase || s.Extra != c.wantExtra {
			t.Errorf("%v + %v is %+v", c.base, c.extra, s)
		}
	}
	if s := Own(Least, 0); s.Kind != gameclock.Total || s.Ahead || Late(Least, 0) != s {
		t.Errorf("with nothing added it is %+v", s)
	}
	if !Slow(Own(time.Minute, 0)) || Slow(Own(3*time.Minute, 0)) || Slow(Offered[0]) {
		t.Error("the panel is slow for other times")
	}
	if !slices.IsSorted(Minutes) || Minutes[0] != Least || Minutes[len(Minutes)-1] != Most || !slices.IsSorted(Seconds) || Seconds[0] != 0 || Seconds[len(Seconds)-1] != Longest {
		t.Errorf("the steps are %v and %v", Minutes, Seconds)
	}
	for _, s := range Offered[1:] {
		if !slices.Contains(Minutes, s.Base) || !slices.Contains(Seconds, s.Extra) {
			t.Errorf("%v + %v is not among the steps", s.Base, s.Extra)
		}
	}
}
