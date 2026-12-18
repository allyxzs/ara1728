package main

import (
	"fmt"
	"math"
)

type Input struct {
	WindKmh    float64 `json:"windKmh"`
	WindDir    string  `json:"windDir"`
	Sun        string  `json:"sun"`
	SideOutPct float64 `json:"sideOutPct"`
	AttackPct  float64 `json:"attackPct"`
	Opponent   string  `json:"opponent"`
	PairStyle  string  `json:"pairStyle"`
}

type Result struct {
	ExpectedRallyValue float64  `json:"expectedRallyValue"`
	WindKmh            float64  `json:"windKmh"`
	ServeTarget        string   `json:"serveTarget"`
	TossAdjustCm       float64  `json:"tossAdjustCm"`
	DefensiveSplitPct  int      `json:"defensiveSplitPct"`
	BlockCall          string   `json:"blockCall"`
	SideOutGrade       string   `json:"sideOutGrade"`
	Recommendations    []string `json:"recommendations"`
}

func DemoInput() Input {
	return Input{WindKmh: 14, WindDir: "head", Sun: "front", SideOutPct: 58,
		AttackPct: 46, Opponent: "floatServe", PairStyle: "blockerDefender"}
}

func oneOf(v string, opts ...string) bool {
	for _, o := range opts {
		if v == o {
			return true
		}
	}
	return false
}

func Analyze(in Input) (Result, error) {
	if in.WindKmh < 0 || in.WindKmh > 60 {
		return Result{}, fmt.Errorf("windKmh must be between 0 and 60")
	}
	if !oneOf(in.WindDir, "head", "tail", "crossLeft", "crossRight") {
		return Result{}, fmt.Errorf("windDir must be head, tail, crossLeft or crossRight")
	}
	if !oneOf(in.Sun, "front", "back", "side") {
		return Result{}, fmt.Errorf("sun must be front, back or side")
	}
	if in.SideOutPct < 0 || in.SideOutPct > 100 || in.AttackPct < -50 || in.AttackPct > 100 {
		return Result{}, fmt.Errorf("sideOutPct must be 0-100 and attackPct -50-100")
	}
	if !oneOf(in.Opponent, "jumpServe", "floatServe", "blocker", "defender") {
		return Result{}, fmt.Errorf("opponent must be jumpServe, floatServe, blocker or defender")
	}
	if !oneOf(in.PairStyle, "balanced", "blockerDefender", "sideout") {
		return Result{}, fmt.Errorf("pairStyle must be balanced, blockerDefender or sideout")
	}
	// Expected value of a side-out rally, in points, from the two efficiencies.
	ev := math.Round((in.SideOutPct/100*0.62+math.Max(0, in.AttackPct)/100*0.38)*1000) / 1000
	toss := math.Round(in.WindKmh*1.4*10) / 10
	if in.WindDir == "tail" {
		toss = math.Round(in.WindKmh*0.8*10) / 10
	}
	target := map[string]string{
		"head":       "deep middle, let the headwind hold the ball in",
		"tail":       "short cross with topspin, the wind carries it long",
		"crossLeft":  "upwind left seam, drift pulls it to the middle",
		"crossRight": "upwind right seam, drift pulls it to the middle",
	}[in.WindDir]
	if in.Sun == "back" {
		target += "; sun behind us, add a high float into their eyes"
	}
	split := 50
	switch in.PairStyle {
	case "blockerDefender":
		split = 38 // defender owns more sand behind the block
	case "sideout":
		split = 46
	}
	if in.Opponent == "blocker" {
		split += 6
	}
	call := map[string]string{
		"jumpServe":  "no block call: both defend, first step back",
		"floatServe": "block line, defender owns the cross and the short",
		"blocker":    "show block, pull off late and dig the shot",
		"defender":   "block angle, defender shades the line cut",
	}[in.Opponent]
	grade := "building"
	switch {
	case in.SideOutPct >= 65:
		grade = "elite"
	case in.SideOutPct >= 55:
		grade = "solid"
	case in.SideOutPct >= 45:
		grade = "shaky"
	}
	recs := []string{
		fmt.Sprintf("Serve target: %s.", target),
		fmt.Sprintf("Defensive split %d/%d with hand signals before every serve.", split, 100-split),
	}
	if in.Sun == "front" {
		recs = append(recs, "Sun in our eyes: setter calls the ball early and the defender wears the cap low.")
	}
	if in.SideOutPct < 50 {
		recs = append(recs, "Side-out below 50%: simplify the first ball — high set, shot to the deep corner.")
	} else {
		recs = append(recs, "Side-out is holding: add a second-tempo option once per rotation to keep the block honest.")
	}
	return Result{ExpectedRallyValue: ev, WindKmh: in.WindKmh, ServeTarget: target,
		TossAdjustCm: toss, DefensiveSplitPct: split, BlockCall: call,
		SideOutGrade: grade, Recommendations: recs}, nil
}

type Bar struct {
	Label string
	Value float64
}

func ChartBars() []Bar {
	r, _ := Analyze(DemoInput())
	return []Bar{
		{"Side-out %", DemoInput().SideOutPct},
		{"Attack eff. %", DemoInput().AttackPct},
		{"Wind km/h", r.WindKmh},
		{"Rally EV x100", r.ExpectedRallyValue * 100},
		{"Def. split %", float64(r.DefensiveSplitPct)},
	}
}
