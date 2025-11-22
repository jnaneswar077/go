// Question 12: K-Nearest Neighbor Classifier on Iris Dataset
package main

import (
    "fmt"
    "log"
    "math"
    "github.com/sjwhitworth/golearn/base"
    "github.com/sjwhitworth/golearn/evaluation"
    "github.com/sjwhitworth/golearn/knn"
)

func main() {
    // Read iris dataset into golearn instances
    irisData, err := base.ParseCSVToInstances("iris.csv", true)
    if err != nil {
        log.Fatal(err)
    }
    
    // Initialize KNN classifier with Euclidean distance and k=2
    knn := knn.NewKnnClassifier("euclidean", "linear", 2)
    
    // Use 5-fold cross-validation
    cv, err := evaluation.GenerateCrossFoldValidationConfusionMatrices(irisData, knn, 5)
    if err != nil {
        log.Fatal(err)
    }
    
    // Get mean accuracy and variance
    mean, variance := evaluation.GetCrossValidatedMetric(cv, evaluation.GetAccuracy)
    stdev := math.Sqrt(variance)
    
    // Output results
    fmt.Printf("%.2f ± %.2f\n", mean, stdev*2)
}
