package main

import (
	"fmt"
	"math"
)

var nEValues = []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 14, 16, 18, 20, 25, 30, 35, 40, 50, 60, 80, 100}

var tableEP = map[float64][]float64{
	0.1:  {8.00, 6.22, 4.06, 3.24, 2.84, 2.64, 2.49, 2.37, 2.27, 2.18, 2.04, 1.94, 1.85, 1.78, 1.72, 1.60, 1.51, 1.44, 1.40, 1.30, 1.25, 1.16, 1.0},
	0.15: {5.33, 4.33, 2.89, 2.35, 2.09, 1.96, 1.86, 1.78, 1.71, 1.65, 1.56, 1.49, 1.43, 1.39, 1.35, 1.27, 1.21, 1.16, 1.13, 1.07, 1.03, 1.0, 1.0},
	0.2:  {4.00, 3.39, 2.31, 1.91, 1.72, 1.62, 1.54, 1.48, 1.43, 1.39, 1.32, 1.27, 1.23, 1.19, 1.16, 1.10, 1.05, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.3:  {2.67, 2.45, 1.74, 1.47, 1.35, 1.28, 1.23, 1.19, 1.16, 1.13, 1.08, 1.05, 1.02, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.4:  {2.00, 1.98, 1.45, 1.25, 1.16, 1.14, 1.12, 1.10, 1.09, 1.07, 1.05, 1.02, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.5:  {1.60, 1.60, 1.34, 1.21, 1.16, 1.13, 1.10, 1.08, 1.07, 1.05, 1.03, 1.02, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.6:  {1.33, 1.33, 1.22, 1.21, 1.16, 1.14, 1.12, 1.08, 1.07, 1.05, 1.03, 1.02, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.7:  {1.14, 1.14, 1.14, 1.12, 1.08, 1.06, 1.04, 1.02, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
	0.8:  {1.0, 1.0, 1.0, 1.06, 1.03, 1.01, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0, 1.0},
}

var tableTotal = map[string]map[float64]float64{
	"1":     {0.1: 8.00, 0.15: 5.33, 0.2: 4.00, 0.3: 2.67, 0.4: 2.00, 0.5: 1.60, 0.6: 1.33, 0.7: 1.14},
	"2":     {0.1: 5.01, 0.15: 3.44, 0.2: 2.69, 0.3: 1.99, 0.4: 1.52, 0.5: 1.24, 0.6: 1.11, 0.7: 1.0},
	"3":     {0.1: 2.4, 0.15: 2.17, 0.2: 1.8, 0.3: 1.42, 0.4: 1.23, 0.5: 1.14, 0.6: 1.08, 0.7: 1.0},
	"4":     {0.1: 2.28, 0.15: 1.73, 0.2: 1.46, 0.3: 1.19, 0.4: 1.06, 0.5: 1.04, 0.6: 1.04, 0.7: 0.97},
	"5":     {0.1: 1.31, 0.15: 1.12, 0.2: 1.02, 0.3: 1.0, 0.4: 0.98, 0.5: 0.96, 0.6: 0.94, 0.7: 0.93},
	"6-8":   {0.1: 1.2, 0.15: 1.0, 0.2: 0.96, 0.3: 0.95, 0.4: 0.94, 0.5: 0.93, 0.6: 0.92, 0.7: 0.91},
	"9-10":  {0.1: 1.1, 0.15: 0.97, 0.2: 0.91, 0.3: 0.91, 0.4: 0.89, 0.5: 0.85, 0.6: 0.9, 0.7: 0.9},
	"10-25": {0.1: 0.8, 0.15: 0.8, 0.2: 0.8, 0.3: 0.85, 0.4: 0.85, 0.5: 0.85, 0.6: 0.89, 0.7: 0.9},
	"25-50": {0.1: 0.75, 0.15: 0.75, 0.2: 0.75, 0.3: 0.75, 0.4: 0.75, 0.5: 0.85, 0.6: 0.85, 0.7: 0.85},
	">50":   {0.1: 0.65, 0.15: 0.65, 0.2: 0.65, 0.3: 0.7, 0.4: 0.7, 0.5: 0.75, 0.6: 0.8, 0.7: 0.8},
}

func calcDeviceUp(nu, cos, U, n, PH, KB, tg float64) map[string]float64 {
	nPH := n * PH
	nPHKB := nPH * KB
	nPHKBtg := nPHKB * tg
	nPHq := n * PH * PH
	Ip := nPH / (math.Sqrt(3) * U * cos * nu)

	return map[string]float64{
		"nPH":     round(nPH),
		"nPHKB":   round(nPHKB),
		"nPHKBtg": round(nPHKBtg),
		"nPHq":    round(nPHq),
		"Ip":      round(Ip),
		"n":       n,
	}
}

func calcDeviceDown(nu, cos, U, n, PH, KB float64) map[string]float64 {
	nPH := n * PH
	nPHKB := nPH * KB
	nPHq := n * PH * PH
	Ip := nPH / (math.Sqrt(3) * U * cos * nu)

	return map[string]float64{
		"nPH":   round(nPH),
		"nPHKB": round(nPHKB),
		"nPHq":  round(nPHq),
		"Ip":    round(Ip),
	}
}

func calcAllUp(a, b, c, d, e, f, g, h map[string]float64, U float64) map[string]float64 {

	all_n := a["n"] + b["n"] + c["n"] + d["n"] + e["n"] + f["n"] + g["n"] + h["n"]

	all_nPH := a["nPH"] + b["nPH"] + c["nPH"] + d["nPH"] +
		e["nPH"] + f["nPH"] + g["nPH"] + h["nPH"]

	all_nPHKB := a["nPHKB"] + b["nPHKB"] + c["nPHKB"] + d["nPHKB"] +
		e["nPHKB"] + f["nPHKB"] + g["nPHKB"] + h["nPHKB"]

	all_nPHKBtg := a["nPHKBtg"] + b["nPHKBtg"] + c["nPHKBtg"] + d["nPHKBtg"] +
		e["nPHKBtg"] + f["nPHKBtg"] + g["nPHKBtg"] + h["nPHKBtg"]

	all_nPHq := a["nPHq"] + b["nPHq"] + c["nPHq"] + d["nPHq"] +
		e["nPHq"] + f["nPHq"] + g["nPHq"] + h["nPHq"]

	all_KB := all_nPHKB / all_nPH

	all_ne := (all_nPH * all_nPH) / all_nPHq

	all_Kp := interpolateValueEP(all_ne, all_KB)

	all_Pp := all_Kp * all_nPHKB

	var all_Qp float64
	if all_ne <= 10 {
		all_Qp = 1.1 * all_nPHKBtg
	} else {
		all_Qp = all_nPHKBtg
	}

	all_Sp := math.Sqrt(all_Pp*all_Pp + all_Qp*all_Qp)

	all_Ip := all_Pp / U

	return map[string]float64{
		"n":       round(all_n),
		"nPH":     round(all_nPH),
		"KB":      round(all_KB),
		"nPHKB":   round(all_nPHKB),
		"nPHKBtg": round(all_nPHKBtg),
		"nPHq":    round(all_nPHq),
		"ne":      round(all_ne),
		"Kp":      round(all_Kp),
		"Pp":      round(all_Pp),
		"Qp":      round(all_Qp),
		"Sp":      round(all_Sp),
		"Ip":      round(all_Ip),
	}
}

func interpolateValueEP(ne, KB float64) float64 {
	if KB != 0.15 {
		KB = math.Round(KB*10) / 10
	}

	values := tableEP[KB]

	for i, v := range nEValues {
		if v == ne {
			return values[i]
		}
	}

	for i := 0; i < len(nEValues)-1; i++ {
		if ne > nEValues[i] && ne < nEValues[i+1] {
			x1 := nEValues[i]
			x2 := nEValues[i+1]
			y1 := values[i]
			y2 := values[i+1]

			return y1 + (y2-y1)*(ne-x1)/(x2-x1)
		}
	}
	return 0
}

func interpolateValueTotal(KB, ne float64) float64 {

	if KB != 0.15 {
		KB = math.Round(KB*10) / 10
	}

	var key string

	switch {
	case ne >= 1 && ne <= 5:
		key = fmt.Sprintf("%.0f", ne)
	case ne >= 6 && ne <= 8:
		key = "6-8"
	case ne >= 9 && ne <= 10:
		key = "9-10"
	case ne > 10 && ne <= 25:
		key = "10-25"
	case ne > 25 && ne <= 50:
		key = "25-50"
	default:
		key = ">50"
	}

	if KB >= 0.7 {
		return tableTotal[key][0.7]
	}

	return tableTotal[key][KB]
}

func calcTotal(n, nPH, nPHKB, nPHKBtg, nPHq, U float64) map[string]float64 {

	KB := nPHKB / nPH
	ne := nPH * nPH / nPHq

	Kp := interpolateValueTotal(KB, ne)

	Pp := Kp * nPHKB
	Qp := Kp * nPHKBtg
	Sp := math.Sqrt(Pp*Pp + Qp*Qp)
	Ip := Pp / U

	return map[string]float64{
		"n":       n,
		"nPH":     round(nPH),
		"KB":      round(KB),
		"nPHKB":   round(nPHKB),
		"nPHKBtg": round(nPHKBtg),
		"nPHq":    round(nPHq),
		"ne":      round(ne),
		"Kp":      round(Kp),
		"Pp":      round(Pp),
		"Qp":      round(Qp),
		"Sp":      round(Sp),
		"Ip":      round(Ip),
	}
}

func round(v float64) float64 {
	return math.Round(v*100) / 100
}
