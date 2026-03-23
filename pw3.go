package main

import (
	"math"
)

// функція густини нормального розподілу
func integrand(x, dev, power float64) float64 {
	return (1 / (dev * math.Sqrt(2*math.Pi))) *
		math.Exp(-math.Pow(x-power, 2)/(2*math.Pow(dev, 2)))
}

// чисельна інтеграція (метод трапецій)
func integrate(f func(float64, float64, float64) float64, a, b, dev, power float64) float64 {

	n := 1000
	h := (b - a) / float64(n)

	sum := 0.0
	for i := 0; i < n; i++ {
		x1 := a + float64(i)*h
		x2 := x1 + h
		sum += (f(x1, dev, power) + f(x2, dev, power)) * h / 2
	}

	return sum
}

func calcPercent(dev, power float64) float64 {

	step := power * 0.05
	down := power - step
	up := power + step

	result := integrate(integrand, down, up, dev, power)

	return result
}

func calc_props(power, dev, price float64) map[string]float64 {

	percent := math.Round(calcPercent(dev, power)*100) / 100

	W1 := power * 24 * percent
	income := W1 * price

	W2 := power * 24 * (1 - percent)
	fine := W2 * price

	result := map[string]float64{
		"beznebalanc": percent * 100,
		"znebalanc":   math.Round((1-percent)*1000) / 10,
		"W1":          math.Round(W1*10) / 10,
		"W2":          math.Round(W2*10) / 10,
		"income":      math.Round(income*10) / 10,
		"fine":        math.Round(fine*10) / 10,
	}

	return result
}
