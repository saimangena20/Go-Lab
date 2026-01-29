package main

import (
	"fmt"
	"log"

	"gonum.org/v1/gonum/mat"
)

func main() {
	Xdata := []float64{
		1, 1, 2,
		1, 2, 1,
		1, 3, 4,
		1, 4, 2,
	}
	ydata := []float64{5, 6, 10, 8}
	X := mat.NewDense(4, 3, Xdata)
	y := mat.NewDense(4, 1, ydata)
	var XT mat.Dense
	XT.Mul(X.T(), X)
	var XTInv mat.Dense
	err := XTInv.Inverse(&XT)
	if err != nil {
		log.Fatal(err)
	}
	var XTy mat.Dense
	XTy.Mul(X.T(), y)
	var beta mat.Dense
	beta.Mul(&XTInv, &XTy)
	fmt.Println("Coefficients(B):")
	fmt.Printf("%v\n", mat.Formatted(&beta))
	var yPred mat.Dense
	yPred.Mul(X, &beta)
	fmt.Println("\nPredictions:")
	fmt.Printf("%v\n", mat.Formatted(&yPred))
}
