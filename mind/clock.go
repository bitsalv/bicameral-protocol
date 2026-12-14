package mind

import (
	"bicameral-protocol/wire"
	"fmt"
	"strconv"
	"time"
)

// Clock is the shared descriptor. A seed fixes the period, while the epoch
// establishes a common origin independently of agent scheduling.
type Clock struct {
	Seed        int64
	EpochUnixMS int64
	PeriodMS    int64
}
type Beat struct {
	Clock
	Number, OpensUnixMS, ClosesUnixMS, NowUnixMS int64
	Decided                                      bool
}

func makeClock(seed int64, epoch time.Time) Clock {
	return Clock{seed, epoch.UnixMilli(), wire.PeriodMS(seed)}
}

func (s *State) beat(actor string, now time.Time) (Beat, error) {
	if s.Clock == nil {
		return Beat{}, fmt.Errorf("this mind has no shared clock")
	}
	c := *s.Clock
	if c.PeriodMS <= 0 {
		return Beat{}, fmt.Errorf("invalid shared period")
	}
	ms := now.UnixMilli()
	if ms < c.EpochUnixMS {
		return Beat{Clock: c, Number: -1, ClosesUnixMS: c.EpochUnixMS, NowUnixMS: ms}, nil
	}
	n := (ms - c.EpochUnixMS) / c.PeriodMS
	opens := c.EpochUnixMS + n*c.PeriodMS
	b := Beat{Clock: c, Number: n, OpensUnixMS: opens, ClosesUnixMS: opens + c.PeriodMS, NowUnixMS: ms}
	for _, e := range s.Events {
		if e.Actor == actor && e.Kind == "decide" && e.Beat == n {
			b.Decided = true
			break
		}
	}
	return b, nil
}

func parseDecision(actor string, args []string) (Event, error) {
	e := Event{Kind: "decide", Actor: actor}
	if len(args) < 6 || !id.MatchString(args[4]) {
		return e, fmt.Errorf("mind decide MIND AGENT BEAT REQUEST pass [PROPOSAL] | emit TO PROPOSAL SYMBOL")
	}
	n, err := strconv.ParseInt(args[3], 10, 64)
	if err != nil || n < 0 {
		return e, fmt.Errorf("invalid beat")
	}
	e.Request, e.Beat = args[4], n
	switch args[5] {
	case "pass":
		if len(args) == 6 {
			return e, nil
		}
		if len(args) == 7 {
			e.Proposal = args[6]
			return e, nil
		}
	case "emit":
		if len(args) == 9 {
			e.Target, e.Proposal, e.Input = args[6], args[7], args[8]
			return e, nil
		}
	}
	return e, fmt.Errorf("decision must be pass [PROPOSAL] or emit TO PROPOSAL SYMBOL")
}
