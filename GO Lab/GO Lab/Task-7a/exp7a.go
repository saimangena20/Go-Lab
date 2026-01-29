package main

import (
	"fmt"
	"math"
)

func sigmoid(z float64) float64 {
	return 1 / (1 + math.Exp(-z))
}
func train(X [][]float64, y []float64, lr float64, epochs int) []float64 {
	w := []float64{0, 0, 0}
	for e := 0; e < epochs; e++ {
		for i := 0; i < len(X); i++ {
			z := w[0] + w[1]*X[i][0] + w[2]*X[i][1]
			pred := sigmoid(z)
			error := y[i] - pred
			w[0] += lr * error
			w[1] += lr * error * X[i][0]
			w[2] += lr * error * X[i][1]
		}
	}
	return w
}

// predict new value(0 or r)
func predict(X []float64, w []float64) float64 {
	z := w[0] + w[1]*X[0] + w[2]*X[1]
	if sigmoid(z) >= 0.5 {
		return 1
	}
	return 0
}
func main() {
	//Example:OR logic(0 or 1)
	X := [][]float64{{0, 0}, {0, 1}, {1, 0}, {1, 1}}
	y := []float64{0, 1, 1, 1}
	weights := train(X, y, 0.1, 1000)
	fmt.Println("Trained weights:", weights)
	for _, X := range X {
		fmt.Printf("Input:%v->Output:%.0f\n", X, predict(X, weights))
	}
}
