// Question 10: Build Linear Regression Model
package main

import (
    "encoding/csv"
    "fmt"
    "log"
    "math"
    "os"
    "strconv"
    "github.com/sajari/regression"
)

func main() {
    // Open training dataset
    f, err := os.Open("training.csv")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()
    
    // Create CSV reader
    reader := csv.NewReader(f)
    reader.FieldsPerRecord = 4
    trainingData, err := reader.ReadAll()
    if err != nil {
        log.Fatal(err)
    }
    
    // Create regression model to predict Sales by TV
    var r regression.Regression
    r.SetObserved("Sales")
    r.SetVar(0, "TV")
    
    // Add training data
    for i, record := range trainingData {
        if i == 0 {
            continue  // Skip header
        }
        
        // Parse Sales (dependent variable)
        yVal, err := strconv.ParseFloat(record[3], 64)
        if err != nil {
            log.Fatal(err)
        }
        
        // Parse TV value (independent variable)
        tvVal, err := strconv.ParseFloat(record[0], 64)
        if err != nil {
            log.Fatal(err)
        }
        
        // Add data point
        r.Train(regression.DataPoint(yVal, []float64{tvVal}))
    }
    
    // Train/fit the model
    r.Run()
    
    // Output model formula
    fmt.Printf("Formula: %v\n", r.Formula)
    
    // Open test dataset
    f, err = os.Open("test.csv")
    if err != nil {
        log.Fatal(err)
    }
    defer f.Close()
    
    // Read test data
    reader = csv.NewReader(f)
    reader.FieldsPerRecord = 4
    testData, err := reader.ReadAll()
    if err != nil {
        log.Fatal(err)
    }
    
    // Evaluate model with Mean Absolute Error
    var mAE float64
    for i, record := range testData {
        if i == 0 {
            continue  // Skip header
        }
        
        // Parse observed Sales
        yObserved, err := strconv.ParseFloat(record[3], 64)
        if err != nil {
            log.Fatal(err)
        }
        
        // Parse TV value
        tvVal, err := strconv.ParseFloat(record[0], 64)
        if err != nil {
            log.Fatal(err)
        }
        
        // Predict Sales
        yPredicted, err := r.Predict([]float64{tvVal})
        
        // Calculate absolute error
        mAE += math.Abs(yObserved - yPredicted) / float64(len(testData))
    }
    
    // Output Mean Absolute Error
    fmt.Printf("MAE: %.2f\n", mAE)
}
