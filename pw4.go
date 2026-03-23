package main

import (
	"math"
)

func calc_task1(U, I, time, powerTp, Sm, Tm float64) map[string]float64 {
	Im := (Sm / 2) / (math.Sqrt(3) * U)
	Impa := 2 * Im
	sek := Im / 1.4

	result := map[string]float64{
		"Im":   math.Round(Im*100) / 100,
		"Impa": math.Round(Impa*100) / 100,
		"sek":  math.Round(sek*100) / 100,
	}

	return result
}

func calc_task2(powerKz, midU, shortU, S float64) map[string]float64 {
	Xc := math.Pow(midU, 2) / powerKz
	Xt := (shortU / 100) * (math.Pow(midU, 2) / S)
	Xsum := Xc + Xt
	Ip0 := midU / (math.Pow(3, 0.5) * Xsum)

	result := map[string]float64{
		"Xc":   math.Round(Xc*100) / 100,
		"Xt":   math.Round(Xt*100) / 100,
		"Xsum": math.Round(Xsum*100) / 100,
		"Ip0":  math.Round(Ip0*100) / 100,
	}

	return result
}

func calc_task3(normR, normX, minR, minX, S float64) map[string]float64 {
	Ukmax := 11.1
	Uvn := 115.0
	Xt := (Ukmax * (math.Pow(Uvn, 2))) / (100 * S)
	Xh := normX + Xt
	Zh := math.Sqrt((math.Pow(normR, 2)) + (math.Pow(Xh, 2)))
	Xhmin := minX + Xt
	Zhmin := math.Sqrt((math.Pow(minR, 2)) + (math.Pow(Xhmin, 2)))

	Ih3 := (Uvn * 1000) / (math.Sqrt(3) * Zh)
	Ih2 := Ih3 * math.Sqrt(3) / 2
	Ih3min := (Uvn * 1000) / (math.Sqrt(3) * Zhmin)
	Ih2min := Ih3min * math.Sqrt(3) / 2

	Unn := 11.0
	kpr := ((math.Pow(Unn, 2)) / (math.Pow(Uvn, 2)))
	Rhn := normR * kpr
	Xhn := Xh * kpr
	Zhn := math.Sqrt((math.Pow(Rhn, 2)) + (math.Pow(Xhn, 2)))
	Rhnmin := minR * kpr
	Xhnmin := Xhmin * kpr
	Zhnmin := math.Sqrt(math.Pow(Rhnmin, 2) + math.Pow(Xhnmin, 2))

	Ih3n := (Unn * 1000) / (math.Sqrt(3) * Zhn)
	Ih2n := Ih3n * math.Sqrt(3) / 2
	Ih3nmin := (Unn * 1000) / (math.Sqrt(3) * Zhnmin)
	Ih2nmin := Ih3nmin * math.Sqrt(3) / 2

	rl := 7.91
	xl := 4.49
	Rsumn := rl + Rhn
	Xsumn := xl + Xhn
	Zsumn := math.Sqrt(math.Pow(Rsumn, 2) + math.Pow(Xsumn, 2))
	Rsumnmin := rl + Rhnmin
	Xsumnmin := xl + Xhnmin
	Zsumnmin := math.Sqrt(math.Pow(Rsumnmin, 2) + math.Pow(Xsumnmin, 2))

	Iln3 := (Unn * 1000) / (math.Sqrt(3) * Zsumn)
	Iln2 := Iln3 * math.Sqrt(3) / 2
	Iln3min := (Unn * 1000) / (math.Sqrt(3) * Zsumnmin)
	Iln2min := Iln3min * math.Sqrt(3) / 2

	result := map[string]float64{
		"Ih3":     math.Round(Ih3*100) / 100,
		"Ih3min":  math.Round(Ih3min*100) / 100,
		"Ih2":     math.Round(Ih2*100) / 100,
		"Ih2min":  math.Round(Ih2min*100) / 100,
		"Ih3n":    math.Round(Ih3n*100) / 100,
		"Ih2n":    math.Round(Ih2n*100) / 100,
		"Ih3nmin": math.Round(Ih3nmin*100) / 100,
		"Ih2nmin": math.Round(Ih2nmin*100) / 100,
		"Iln3":    math.Round(Iln3*100) / 100,
		"Iln2":    math.Round(Iln2*100) / 100,
		"Iln3min": math.Round(Iln3min*100) / 100,
		"Iln2min": math.Round(Iln2min*100) / 100,
	}

	return result
}
