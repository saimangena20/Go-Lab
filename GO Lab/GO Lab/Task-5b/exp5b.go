package main

import (
	"fmt"
)

// Compute accuracy, precision, recall, Auc
func metrics(yTrue, yPred []int, yScore []float64) (float64, float64, float64, float64) {
	n := len(yTrue)
	tp, tn, fp, fn := 0, 0, 0, 0
	// confusion matrix
	for i := 0; i < n; i++ {
		if yTrue[i] == 1 && yPred[i] == 1 {
			tp++
		} else if yTrue[i] == 0 && yPred[i] == 0 {
			tn++
		} else if yTrue[i] == 0 && yPred[i] == 1 {
			fp++
		} else if yTrue[i] == 1 && yPred[i] == 0 {
			fn++
		}
	}
	accuracy := float64(tp+tn) / float64(tp+tn+fp+fn)
	precision := 0.0
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	recall := 0.0
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	// ---simple Auc(pairwise comparison)---
	posScores, negScores := []float64{}, []float64{}
	for i := 0; i < n; i++ {
		if yTrue[i] == 1 {
			posScores = append(posScores, yScore[i])
		} else {
			negScores = append(negScores, yScore[i])
		}
	}
	count := 0.0
	total := float64(len(posScores) * len(negScores))
	for _, ps := range posScores {
		for _, ns := range negScores {
			if ps > ns {
				count += 1
			} else if ps == ns {
				count += 0.5
			}
		}
	}
	auc := 0.0
	if total > 0 {
		auc = count / total
	}
	return accuracy, precision, recall, auc
}
func main() {
	yTrue := []int{1, 0, 1, 1, 0, 0, 1, 0}
	yPred := []int{1, 0, 1, 0, 0, 1, 1, 0}
	yScore := []float64{0.9, 0.2, 0.8, 0.4, 0.1, 0.6, 0.7, 0.3}
	accuracy, precision, recall, auc := metrics(yTrue, yPred, yScore)
	fmt.Printf("Accuracy: %.4f\n", accuracy)
	fmt.Printf("Precision: %.4f\n", precision)
	fmt.Printf("Recall: %.4f\n", recall)
	fmt.Printf("AUC: %.4f\n", auc)
}
