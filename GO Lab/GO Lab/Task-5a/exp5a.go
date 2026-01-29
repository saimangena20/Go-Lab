package main

import (
	"fmt"
	"math"
)

func meanSquaredError(yTrue, yPred []float64) float64 {
	n := len(yTrue)
	sum := 0.0
	for i := 0; i < n; i++ {
		diff := yTrue[i] - yPred[i]
		sum += diff * diff

	}
	return sum / float64(n)
}
func meanAbsoluteError(yTrue, yPred []float64) float64 {
	n := len(yTrue)
	sum := 0.0
	for i := 0; i < n; i++ {
		sum += math.Abs(yTrue[i] - yPred[i])
	}
	return sum / float64(n)
}
func rSquared(yTrue, yPred []float64) float64 {
	n := len(yTrue)
	meanY := 0.0
	for _, v := range yTrue {
		meanY += v
	}
	meanY /= float64(n)
	ssTot, ssRes := 0.0, 0.0
	for i := range yTrue {
		ssRes += (yTrue[i] - yPred[i]) * (yTrue[i] - yPred[i])
		ssTot += (yTrue[i] - meanY) * (yTrue[i] - meanY)
	}
	return 1 - (ssRes / ssTot)
}
func main() {
	yTrue := []float64{3.0, -0.5, 2.0, 7.0}
	yPred := []float64{2.5, 0.0, 2.1, 7.8}
	mse := meanSquaredError(yTrue, yPred)
	mae := meanAbsoluteError(yTrue, yPred)
	r2 := rSquared(yTrue, yPred)
	fmt.Printf("Mean Squared Erroe(MSE):%4f\n", mse)
	fmt.Printf("Mean Absolute Error(MAE):%4f\n", mae)
	fmt.Printf("RSquared(r2):%4f\n", r2)
}
