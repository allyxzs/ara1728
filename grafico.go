package main

import (
	"fmt"
	"strings"
)

func GraficoSVG() string {
	bars := ChartBars()
	top := 1.0
	for _, b := range bars {
		if b.Value > top {
			top = b.Value
		}
	}
	var sb strings.Builder
	height := 64 + len(bars)*52 + 24
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="920" height="%d" viewBox="0 0 920 %d"><rect width="920" height="%d" rx="24" fill="#0b1222"/>`, height, height, height)
	fmt.Fprintf(&sb, `<text x="28" y="40" fill="#ffffff" font-size="24" font-weight="800">ara1728 Beach Volleyball Notebook — demo</text>`)
	for i, b := range bars {
		y := 64 + i*52
		w := 560 * b.Value / top
		fmt.Fprintf(&sb, `<text x="28" y="%d" fill="#c7d3ee" font-size="17">%s</text>`, y+22, b.Label)
		fmt.Fprintf(&sb, `<rect x="230" y="%d" width="%.1f" height="30" rx="8" fill="#22d3ee"/>`, y, w)
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" fill="#ffffff" font-size="17" font-weight="700">%.1f</text>`, 242+w, y+22, b.Value)
	}
	sb.WriteString("</svg>\n")
	return sb.String()
}
