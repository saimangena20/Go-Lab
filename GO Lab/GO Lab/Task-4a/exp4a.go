package main

import (
	"fmt"

	"gonum.org/v1/gonum/mat"
)

func main() {
	vec1 := mat.NewVecDense(3, []float64{10, 20, 30})
	fmt.Println("Vector:\n", mat.Formatted(vec1))
	fmt.Println("First Element:", vec1.AtVec(0))
	fmt.Println("Second Element:", vec1.AtVec(1))
	fmt.Println("Third Element:", vec1.AtVec(2))
	vec1.SetVec(1, 100.0)
	fmt.Println("Vector:\n", mat.Formatted(vec1))
	//matrix
	mat1 := mat.NewDense(3, 2, []float64{10, 20, 30, 40, 50, 60})
	fmt.Println("Matrix:\n", mat.Formatted(mat1))
	fmt.Println("First Row:\n", mat.Formatted(mat1.RowView(0)))
	fmt.Println("First Column:\n", mat.Formatted(mat1.ColView(0)))
	fmt.Println("Element at [2,1]:", mat1.At(2, 1))
	mat1.SetRow(0, []float64{1, 2})
	fmt.Println("Matrix:\n", mat.Formatted(mat1))
	//matrix operations
	mat1 = mat.NewDense(3, 2, []float64{1, 2, 30, 40, 50, 60})
	mat2 := mat.NewDense(3, 2, []float64{1, 2, 3, 4, 5, 6})
	mat3 := mat.NewDense(3, 2, nil)
	mat3.Add(mat1, mat2)
	fmt.Println("Matrix:\n", mat.Formatted(mat3))
	mat3.Sub(mat1, mat2)
	fmt.Println("Matrix:\n", mat.Formatted(mat3))
	mat4 := mat.NewDense(2, 3, []float64{1, 1, 1, 1, 1, 1})
	mat5 := mat.NewDense(3, 3, nil)
	mat5.Product(mat1, mat4)
	fmt.Println("Matrix:\n", mat.Formatted(mat5))
}
