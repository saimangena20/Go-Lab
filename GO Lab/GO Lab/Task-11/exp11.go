package main

import (
	"fmt"
)

func estimateAR1(data []float64) float64 {
	n := len(data)
	num, den := 0.0, 0.0
	for i := 1; i < n; i++ {
		num += data[i] * data[i-1]
		den += data[i-1] * data[i-1]
	}
	return num / den
}
func forecastAR1(data []float64, phi float64, h int) []float64 {
	last := data[len(data)-1]
	preds := make([]float64, h)
	for i := 0; i < h; i++ {
		next := phi * last
		preds[i] = next
		last = next
	}
	return preds
}
func main() {
	data := []float64{2.0, 2.5, 3.0, 3.4, 3.9, 4.3}
	phi := estimateAR1(data)
	fmt.Printf("Estimated AR(1) coefficient : %.3f\n", phi)
	future := forecastAR1(data, phi, 5)
	fmt.Printf("Next 5 forecasted values: %.3f", future)
}
