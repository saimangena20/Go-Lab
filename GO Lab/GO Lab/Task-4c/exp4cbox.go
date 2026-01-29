package main

import (
	"fmt"
	"log"
	"math/rand"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

func main() {
	//rand.Seed(time.Now().UnixNano())
	n := 200
	values := make(plotter.Values, n)
	for i := range values {
		values[i] = rand.NormFloat64()
	}
	boxPlot := plot.New()
	boxPlot.Title.Text = "Box Plot of Data"
	boxPlot.Y.Label.Text = "Value"
	box, err := plotter.NewBoxPlot(vg.Points(40), 0, values)
	if err != nil {
		log.Fatal(err)
	}
	boxPlot.Add(box)
	if err := boxPlot.Save(4*vg.Inch, 4*vg.Inch, "boxplot.png"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("box Plot saved as Boxplot.png")
}
