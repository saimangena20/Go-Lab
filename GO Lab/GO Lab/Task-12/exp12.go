package main

import (
	"fmt"
	"math"
	"math/rand"
)

func sigmoid(x float64) float64 {
	return 1 / (1 + math.Exp(-x))
}
func sigmoidDer(x float64) float64 {
	return x * (1 - x)
}
func main() {
	rand.Seed(1)
	inputs := [][]float64{
		{0, 0},
		{0, 1},
		{1, 0},
		{1, 1},
	}
	targets := []float64{0, 1, 1, 0}
	w1 := rand.Float64()
	w2 := rand.Float64()
	w3 := rand.Float64()
	w4 := rand.Float64()
	w5 := rand.Float64()
	w6 := rand.Float64()

	b1 := rand.Float64()
	b2 := rand.Float64()
	b3 := rand.Float64()
	lr := 0.5

	for epoch := 0; epoch < 10000; epoch++ {
		for i := 0; i < 4; i++ {
			x1, x2 := inputs[i][0], inputs[i][1]
			y := targets[i]
			h1 := sigmoid(x1*w1 + x2*w2 + b1)
			h2 := sigmoid(x1*w3 + x2*w4 + b2)
			output := sigmoid(h1*w5 + h2*w6 + b3)
			err := y - output
			d_output := err * sigmoidDer(output)
			d_h1 := d_output * w5 * sigmoidDer(h1)
			d_h2 := d_output * w6 * sigmoidDer(h2)

			w5 += lr * d_output * h1
			w6 += lr * d_output * h2
			b3 += lr * d_output

			w1 += lr * d_h1 * x1
			w2 += lr * d_h1 * x2
			b1 += lr * d_h1

			w3 += lr * d_h2 * x1
			w4 += lr * d_h2 * x2
			b2 += lr * d_h2
		}
	}
	for _, in := range inputs {
		h1 := sigmoid(in[0]*w1 + in[1]*w2 + b1)
		h2 := sigmoid(in[0]*w3 + in[1]*w4 + b2)
		out := sigmoid(h1*w5 + h2*w6 + b3)
		fmt.Printf("Input :%v -> output: %.3f\n", in, out)
	}
}
