package main

import (
	"os"

	"github.com/wcharczuk/go-chart/v2"
)

func main() {
	data := []string{"Apple", "Banana", "Apple", "Orange", "Banana", "Apple"}
	counts := make(map[string]int)
	for _, v := range data {
		counts[v]++
	}
	bars := []chart.Value{}
	for label, count := range counts {
		bars = append(bars, chart.Value{
			Value: float64(count),
			Label: label,
		})
		graph := chart.BarChart{
			Title: "Dicrete Histogram",
			Bars:  bars,
		}
		f, _ := os.Create("discrete_histogram_counts.png")
		defer f.Close()
		graph.Render(chart.PNG, f)
	}
}
