package wire

type Config struct {
	Seed                          int64
	Alpha, Gamma, Rate            float64
	Bridge                        bool
	Steps, Calls, Seconds, Tokens int
}
type Choice struct {
	T, Agent, Context, A, B int
	ScoreA, ScoreB          float64
}
