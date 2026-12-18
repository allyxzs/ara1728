package main

import (
	"strings"
	"testing"
)

func TestDemoGradeAndSplit(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.SideOutGrade != "solid" {
		t.Fatalf("grade = %s, want solid", r.SideOutGrade)
	}
	if r.DefensiveSplitPct != 38 {
		t.Fatalf("split = %d, want 38", r.DefensiveSplitPct)
	}
	if r.ExpectedRallyValue <= 0 || r.ExpectedRallyValue >= 1 {
		t.Fatalf("EV out of range: %v", r.ExpectedRallyValue)
	}
}

func TestWindChangesTarget(t *testing.T) {
	in := DemoInput()
	head, _ := Analyze(in)
	in.WindDir = "crossLeft"
	cross, _ := Analyze(in)
	if head.ServeTarget == cross.ServeTarget {
		t.Fatal("serve target should change with wind direction")
	}
	if !strings.Contains(cross.ServeTarget, "upwind") {
		t.Fatalf("cross target = %s", cross.ServeTarget)
	}
}

func TestBetterSideOutRaisesEV(t *testing.T) {
	in := DemoInput()
	low, _ := Analyze(in)
	in.SideOutPct = 75
	high, _ := Analyze(in)
	if high.ExpectedRallyValue <= low.ExpectedRallyValue {
		t.Fatal("EV should rise with side-out")
	}
	if high.SideOutGrade != "elite" {
		t.Fatalf("grade = %s, want elite", high.SideOutGrade)
	}
}

func TestInvalidInputs(t *testing.T) {
	for _, mutate := range []func(*Input){
		func(i *Input) { i.WindKmh = 99 },
		func(i *Input) { i.WindDir = "up" },
		func(i *Input) { i.SideOutPct = 140 },
		func(i *Input) { i.Opponent = "robot" },
	} {
		in := DemoInput()
		mutate(&in)
		if _, err := Analyze(in); err == nil {
			t.Fatalf("expected error for %+v", in)
		}
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("chart must be deterministic")
	}
	if !strings.Contains(GraficoSVG(), "#22d3ee") {
		t.Fatal("chart must use the accent color")
	}
}
