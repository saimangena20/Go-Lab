package main

import (
	"fmt"
	"math"

	"gonum.org/v1/gonum/stat"
)

func main() {
	//statistical measures
	s1 := []float64{2, 3, 4, 4}
	fmt.Println("Mean:", stat.Mean(s1, nil))
	modeval, modecount := stat.Mode(s1, nil)
	fmt.Println("Mode:", modeval, "Count:", modecount)
	fmt.Println("Median:", stat.Quantile(0.5, stat.Empirical, s1, nil))
	fmt.Println("Variance:", stat.Variance(s1, nil))
	fmt.Println("Standard Deviation:", math.Sqrt(stat.Variance(s1, nil)))
}
