package main

import (
	"fmt"
	"os"

	"github.com/go-gota/gota/dataframe"
)

func main() {
	file, error := os.Open("StudentsPerformance.csv")
	if error != nil {
		panic(error)
	}
	df := dataframe.ReadCSV(file)
	fmt.Println(df)
	file.Close()
	fmt.Println(df.Describe())
	fmt.Println("Columns Names :", df.Names())
	fmt.Println("Columns Rows :", df.Nrow())
	fmt.Println("Columns Columns :", df.Ncol())
	rows, cols := df.Dims()
	fmt.Printf("Dimensions :(%d, %d)\n", rows, cols)
	fmt.Println("Data Types :", df.Types())
	fmt.Println(df.Subset([]int{0, 13}))
	fmt.Println(df.Col("gender").Subset([]int{1, 2, 3}))
	fmt.Println(df.Select("gender").Subset([]int{0, 13}))
	fmt.Println(df.Select([]string{"gender", "math score"}))
	filtered_df1 := df.Filter(dataframe.F{Colname: "gender", Comparator: "==", Comparando: "Female"})
	fmt.Println(filtered_df1)
	filtered_df2 := df.Filter(dataframe.F{Colname: "math score", Comparator: ">=", Comparando: 80})
	fmt.Println(filtered_df2)
	filtered_df3 := df.Filter(dataframe.F{Colname: "math score", Comparator: ">=", Comparando: 80}).Filter(dataframe.F{Colname: "gender", Comparator: "==", Comparando: "Female"})
	fmt.Println(filtered_df3)
	math := df.Col("math score")
	fmt.Println("Minimum Math Score :", math.Min())
	fmt.Println("Maximum Math Score :", math.Max())
	fmt.Printf("Average Math Score :%.0f", math.Mean())
}