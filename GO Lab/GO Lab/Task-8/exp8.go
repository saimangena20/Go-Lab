package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
)

func main() {
	f, err := os.Open("Iris.csv")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	lines, _ := csv.NewReader(f).ReadAll()
	data := make([]struct {
		feat  []float64
		label string
	}, len(lines))
	for i, l := range lines {
		feat := make([]float64, 4)
		for j := 0; j < 4; j++ {
			feat[j], _ = strconv.ParseFloat(l[j], 64)
		}
		data[i] = struct {
			feat  []float64
			label string
		}{feat, l[4]}
	}
	train, test := data[:131], data[131:]
	k := 3
	correct := 0
	for _, t := range test {
		votes := make(map[string]int)
		for i := 0; i < k; i++ {
			minldx := -1
			minDist := math.MaxFloat64
			for j, s := range train {
				dist := 0.0
				for f := 0; f < 4; f++ {
					diff := s.feat[f] - t.feat[f]
					dist += diff * diff
				}
				dist = math.Sqrt(dist)
				if dist < minDist {
					minDist = dist
					minldx = j
				}
			}
			votes[train[minldx].label]++
			train[minldx].feat[0] = math.MaxFloat64
		}
		maxVotes := 0
		pred := ""
		for l, v := range votes {
			if v > maxVotes {
				maxVotes = v
				pred = l
			}
		}
		fmt.Printf("Actual:%s,predicted:%s\n", t.label, pred)
		if pred == t.label {
			correct++
		}
	}
	fmt.Printf("Accuracy:%.2f%%\n", float64(correct)/float64(len(test))*100)
}
