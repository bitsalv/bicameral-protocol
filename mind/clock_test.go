package mind

import (
	"testing"
	"time"
)

func TestSharedBeat(t *testing.T) {
	epoch := time.Unix(100, 0)
	c := makeClock(42, epoch)
	if c.PeriodMS != makeClock(42, epoch.Add(time.Hour)).PeriodMS {
		t.Fatal("wall time changed the seeded period")
	}
	s := State{Clock: &c, Events: []Event{{Kind: "decide", Actor: "a", Beat: 0}}}
	for _, check := range []struct {
		when    time.Time
		number  int64
		decided bool
	}{
		{epoch.Add(-time.Millisecond), -1, false},
		{epoch, 0, true},
		{epoch.Add(time.Duration(c.PeriodMS) * time.Millisecond), 1, false},
	} {
		b, err := s.beat("a", check.when)
		if err != nil || b.Number != check.number || b.Decided != check.decided {
			t.Fatalf("beat %#v, error %v", b, err)
		}
		other, err := s.beat("b", check.when)
		if err != nil || other.Number != b.Number || other.Decided {
			t.Fatalf("other beat %#v, error %v", other, err)
		}
	}
}
