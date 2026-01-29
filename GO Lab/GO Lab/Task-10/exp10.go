package main

import (
	"fmt"
	"math"
)

type Point struct {
	x, y float64
}

func distance(a, b Point) float64 {
	return math.Sqrt((a.x-b.x)*(a.x-b.x) + (a.y-b.y)*(a.y-b.y))
}
func main() {
	points := []Point{
		{1, 2}, {2, 1}, {3, 4}, {5, 7}, {3, 3}, {8, 7},
	}
	k := 2
	centroids := []Point{points[0], points[3]}
	assignments := make([]int, len(points))
	for iter := 0; iter < 5; iter++ {
		for i, p := range points {
			minDist := math.MaxFloat64
			for j, c := range centroids {
				d := distance(p, c)
				if d < minDist {
					minDist = d
					assignments[i] = j
				}
			}
		}
		counts := make([]int, k)
		newCentroids := make([]Point, k)
		for i, a := range assignments {
			newCentroids[a].x += points[i].x
			newCentroids[a].y += points[i].y
			counts[a]++
		}
		for i := 0; i < k; i++ {
			newCentroids[i].x /= float64(counts[i])
			newCentroids[i].y /= float64(counts[i])
		}
		centroids = newCentroids
	}
	fmt.Println("Centroids:")
	for i, c := range centroids {
		fmt.Printf("Cluster %d:(%.2f,%.2f)\n", i, c.x, c.y)
	}
	fmt.Println("Assignments:")
	for i, a := range assignments {
		fmt.Printf("Point(%.2f,%.2f)->Cluster %d\n", points[i].x, points[i].y, a)
	}
}
