package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
)

// Iris data
type Iris struct {
	Features []float64
	Label    string
}

// Node of the tree
type Node struct {
	Feature   int
	Threshold float64
	Label     string
	Left      *Node
	Right     *Node
}

// Load CSV
func loadCSV(filename string) []Iris {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	lines, _ := csv.NewReader(f).ReadAll()
	data := make([]Iris, len(lines))
	for i, line := range lines {
		features := make([]float64, len(line)-1)
		for j := 0; j < len(line)-1; j++ {
			features[j], _ = strconv.ParseFloat(line[j], 64)
		}
		data[i] = Iris{Features: features, Label: line[len(line)-1]}
	}
	return data
}

// Simple prediction : chech one feature threshold
func predict(node *Node, sample []float64) string {
	if node.Label != "" {
		return node.Label
	}
	if sample[node.Feature] <= node.Threshold {
		return predict(node.Left, sample)
	} else {
		return predict(node.Right, sample)
	}
}

func main() {
	data := loadCSV("iris.csv")
	// Simple hardcoded tree for demo (just splits on first feature)
	tree := &Node{
		Feature:   0,
		Threshold: 5.0,
		Left:      &Node{Label: "Iris-setosa"},
		Right: &Node{
			Feature:   0,
			Threshold: 6.5,
			Left:      &Node{Label: "Iris-versicolor"},
			Right:     &Node{Label: "Iris-virginica"},
		},
	}
	// Test
	for i, sample := range data[:5] {
		fmt.Printf("Sample %d: Actual: %s, Predicted: %s\n", i+1, sample.Label, predict(tree, sample.Features))
	}
}
