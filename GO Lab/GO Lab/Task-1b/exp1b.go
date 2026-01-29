package main

import (
	"fmt"
	"os"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

func ColumnMean(col series.Series) float64 {
	sum := 0.0
	count := 0.0
	for i := 0; i < col.Len(); i++ {
		if col.Elem(i).IsNA() {
			continue
		}
		sum += col.Elem(i).Float()
		count++
	}
	return sum / count
}
func FillColumn(col series.Series, name string, mean float64) series.Series {
	newCol := series.New([]float64{}, series.Float, name)
	for i := 0; i < col.Len(); i++ {
		elem := col.Elem(i)
		if elem.IsNA() {
			newCol.Append(mean)
		} else {
			newCol.Append(elem)
		}
	}
	return newCol
}
func main() {
	f, err := os.Open("Iris.csv")
	if err != nil {
		panic(err)
	}
	df := dataframe.ReadCSV(f)
	f.Close()
	cols := df.Names()
	inputCols := cols[0 : len(cols)-1]
	fmt.Println("Original Dataframe:")
	fmt.Println(df)
	//fmt.Println("Input Columns names:",inputCols)
	for _, name := range inputCols {
		col := df.Col(name)
		mean := 0.0
		if !col.HasNaN() {
			continue
		}
		fmt.Println("Column that has missing values:", name)
		mean = ColumnMean(col)
		fmt.Println("Mean of", name, "=", mean)
		newSeries := FillColumn(col, name, mean)
		df = df.Mutate(newSeries)
	}
	fmt.Println("\n\nImputed Dataframe:")
	fmt.Println(df)
}
