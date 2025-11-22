// Question 14: Build Decision Tree on Iris Dataset
package main

import (
    "fmt"
    "log"
    "math"
    "github.com/sjwhitworth/golearn/base"
    "github.com/sjwhitworth/golearn/evaluation"
    "github.com/sjwhitworth/golearn/trees"
    "golang.org/x/exp/rand"
)
func main() {
    // Read iris dataset
    irisData, err := base.ParseCSVToInstances("iris.csv", true)
    if err != nil {
        log.Fatal(err)
    }
    // Seed random processes for consistency
    rand.Seed(44111342)
    // Create ID3 decision tree with 0.6 train-prune split
    // 60% for training, 40% for pruning
    tree := trees.NewID3DecisionTree(0.6)
    
    // Use 5-fold cross-validation
    cv, err := evaluation.GenerateCrossFoldValidationConfusionMatrices(irisData, tree, 5)
    if err != nil {
        log.Fatal(err)
    }
    // Get mean accuracy and standard deviation
    mean, variance := evaluation.GetCrossValidatedMetric(cv, evaluation.GetAccuracy)
    stdev := math.Sqrt(variance)
    
    // Output results
    fmt.Printf("%.2f ± %.2f\n", mean, stdev*2)
}
