package main

import (
	"fmt"
	"math"
	"strconv"
)

type Component struct {
	W  float64
	TB float64
	Nu float64
	Tp float64
}

var table = map[string]Component{
	"PL110": {0.007, 10, 0.167, 35},
	"PL35":  {0.02, 8, 0.167, 35},
	"PL10":  {0.02, 10, 0.167, 35},
	"KL10t": {0.03, 44, 1, 9},
	"KL10k": {0.005, 17.5, 1, 9},
	"T110":  {0.015, 100, 1, 43},
	"T35":   {0.02, 80, 1, 28},
	"T10k":  {0.005, 60, 0.5, 10},
	"T10p":  {0.05, 60, 0.5, 10},
	"B110":  {0.01, 30, 0.1, 30},
	"B10m":  {0.02, 15, 0.33, 15},
	"B10v":  {0.01, 15, 0.33, 15},
	"con":   {0.03, 2, 0.167, 5},
	"AB":    {0.05, 4, 0.33, 10},
	"ED6":   {0.1, 160, 0.5, 0},
	"ED0":   {0.1, 50, 0.5, 0},
}

func calcW(components []string, lines []string, num string) (float64, float64, float64) {

	woc := 0.0
	toc := 0.0
	maxTp := 0.0

	for _, component := range components {

		c := table[component]

		woc += c.W
		toc += c.W * c.TB

		val := c.Tp * c.Nu
		if val > maxTp {
			maxTp = val
		}
	}

	if len(lines) >= 2 && lines[0] != "" && lines[1] != "" {

		n, _ := strconv.Atoi(lines[1])
		if n > 0 {

			c := table[lines[0]]

			woc += c.W * float64(n)
			toc += c.W * float64(n) * c.TB

			val := c.Tp * c.Nu
			if val > maxTp {
				maxTp = val
			}
		}
	}

	if len(lines) >= 4 && lines[2] != "" && lines[3] != "" {

		n, _ := strconv.Atoi(lines[3])
		if n > 0 {

			c := table[lines[2]]

			woc += c.W * float64(n)
			toc += c.W * float64(n) * c.TB

			val := c.Tp * c.Nu
			if val > maxTp {
				maxTp = val
			}
		}
	}

	if num != "" {

		n, _ := strconv.Atoi(num)
		c := table["con"]

		woc += float64(n) * c.W
		toc += float64(n) * c.W * c.TB

		val := c.Tp * c.Nu
		if val > maxTp {
			maxTp = val
		}
	}

	return woc,
		math.Round((toc/woc)*100) / 100,
		math.Round((1.2*maxTp/8760)*1000000) / 1000000
}

func calcAll(components []string, lines []string, num string) string {

	woc, toc, kMax := calcW(components, lines, num)

	kaoc := toc * woc / 8760
	kaoc = math.Round(kaoc*100000) / 100000

	wdk := 2 * woc * (kMax + kaoc)
	wdk = math.Round(wdk*100000) / 100000

	wdc := wdk + 0.02

	if woc > wdc {
		return fmt.Sprintf(
			"Надійність двоколової системи є вищою ніж одноколової.\n Частота відмов одноколової > двоколової (%.5f > %.5f)",
			woc, wdc)
	} else if woc < wdc {
		return fmt.Sprintf(
			"Надійність одноколової системи є вищою ніж двоколової.\n Частота відмов одноколової < двоколової (%.5f < %.5f)",
			woc, wdc)
	}

	return fmt.Sprintf(
		"Надійність обох систем однакова\n Частота відмов (%.5f = %.5f)",
		woc, wdc)
}

func calcCost(prices []string) string {

	mwa := 14900.0
	mwp := 132400.0

	p1, _ := strconv.ParseFloat(prices[0], 64)
	p2, _ := strconv.ParseFloat(prices[1], 64)

	cost := p1*mwa + p2*mwp

	return fmt.Sprintf("Збитки від перерв електропостачання = %.2f грн.", cost)
}
